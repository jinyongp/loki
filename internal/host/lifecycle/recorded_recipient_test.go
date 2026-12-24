package lifecycle

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"filippo.io/age"
	"loki/internal/control/appvalues"
)

// Releases through 0.2.23 journaled X25519 recipients. An upgraded host must
// still open and replay those records while every new operation is refused.
func TestJournalReadsRecordedX25519RecipientsWithoutAdmittingNewOnes(t *testing.T) {
	root := privateLifecycleRoot(t)
	lock, err := AcquireOperationLock(root)
	if err != nil {
		t.Fatal(err)
	}
	defer lock.Close()
	open := func() *OperationJournal {
		t.Helper()
		j, err := OpenOperationJournal(root, lock, OperationJournalOptions{})
		if err != nil {
			t.Fatal(err)
		}
		return j
	}
	legacy, err := age.GenerateX25519Identity()
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	migration := migrationIntentFixture(t, root)
	postQuantum := migration.Recipient
	migration.Recipient = legacy.Recipient().String()

	j := open()
	if _, err := j.BeginSecretMigration(migration, now); !errors.Is(err, appvalues.ErrPostQuantumRecipient) {
		t.Fatal("new migration recipient", err)
	}
	backup, err := j.Begin(OperationBackup, operationPlanFixture(t, now), now)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := j.requireMaintenance(backup.ID, false); err != nil {
		t.Fatal(err)
	}
	identity := migration.Before
	identity.Version, identity.PolicySHA256 = 2, migration.ExpectedPolicy
	intent := ApplicationBackupIntent{Version: 1, Operation: MigrationOperationUUID(backup.ID), Identity: identity, Policy: migration.ExpectedPolicy, Resources: migration.Plan.Resources, Recipient: migration.Recipient, Directory: filepath.Join(root, "logical-backup")}
	if _, err := j.BeginApplicationBackup(backup.ID, intent, now); !errors.Is(err, appvalues.ErrPostQuantumRecipient) {
		t.Fatal("new backup recipient", err)
	}

	// Persist the exact record that an earlier release would have written.
	recorded := j.records[backup.ID]
	recorded.ApplicationBackup = &ApplicationBackupCheckpoint{Intent: intent, Exports: []appvalues.ApplicationExportProof{}}
	if err := j.persist(recorded, true); err != nil {
		t.Fatal(err)
	}
	j = open()
	replay, err := j.BeginApplicationBackup(backup.ID, intent, now)
	if err != nil || replay.ApplicationBackup.Intent.Recipient != intent.Recipient {
		t.Fatal("recorded backup did not survive the upgrade", err)
	}
	changed := intent
	changed.Recipient = postQuantum
	if _, err := j.BeginApplicationBackup(backup.ID, changed, now); err == nil {
		t.Fatal("recorded backup changed its original recipient")
	}
}

// The admitted program encrypts the source archive, so an X25519 migration may
// continue only when an earlier release already recorded its archive.
func TestRecordedX25519MigrationCannotCreateItsSourceArchive(t *testing.T) {
	legacy, err := age.GenerateX25519Identity()
	if err != nil {
		t.Fatal(err)
	}
	intent := migrationIntentFixture(t, privateLifecycleRoot(t))
	record := OperationRecord{SecretMigration: &SecretMigrationOperation{Intent: intent}}
	if err := record.RequireMigrationArchiveRecipient(); err != nil {
		t.Fatal("post-quantum archive", err)
	}
	record.SecretMigration.Intent.Recipient = legacy.Recipient().String()
	if err := record.RequireMigrationArchiveRecipient(); !errors.Is(err, appvalues.ErrPostQuantumRecipient) || !strings.Contains(err.Error(), "rollback --approve") {
		t.Fatal("new X25519 archive", err)
	}
	record.SecretMigration.Archive = &MigrationArchiveCheckpoint{CipherSHA256: strings.Repeat("a", 64), Bytes: 1}
	if err := record.RequireMigrationArchiveRecipient(); err != nil {
		t.Fatal("recorded X25519 archive could not continue", err)
	}
}
