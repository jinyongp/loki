//go:build linux

package compose

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"filippo.io/age"
	"loki/internal/control/appvalues"
	controlpolicy "loki/internal/control/policy"
	"loki/internal/host/lifecycle"
)

// An admitted restore blocks backup reconfiguration, so an upgraded X25519
// configuration must be refused while the operator can still replace it.
func TestApplicationRestoreRefusesUnusableSafetyRecipientBeforeAdmission(t *testing.T) {
	legacy, err := age.GenerateX25519Identity()
	if err != nil {
		t.Fatal(err)
	}
	b, runner, _ := composeBackendFixture(t)
	if err := os.WriteFile(filepath.Join(b.root, "application-backup.json"), []byte(`{"recipient":"`+legacy.Recipient().String()+`"}`), 0600); err != nil {
		t.Fatal(err)
	}
	generation := composeGeneration(t, "0.49.0", "a")
	policy, reference := strings.Repeat("b", 64), filepath.Join(b.snapshotRoot, "recorded")
	identity := appvalues.ApplicationIdentity{Version: 2, UID: 10006, GID: 10006, AgentUID: 10000, MetadataGID: 10001, DeploymentID: "deployment-" + strings.Repeat("a", 32), RunnerID: "123e4567-e89b-42d3-a456-426614174441", ActiveGeneration: strings.Repeat("a", 32), PolicySHA256: policy}
	image := "ghcr.io/jinyongp/loki@" + generation.Spec.CoreImageDigest
	intent := lifecycle.ApplicationRestoreIntent{
		Version: 1, Mode: "compose", BackupID: "sha256:" + strings.Repeat("c", 64), RuntimeRef: reference,
		Backup: lifecycle.ApplicationBackupCheckpoint{
			Intent:  lifecycle.ApplicationBackupIntent{Version: 1, Operation: "123e4567-e89b-42d3-a456-426614174442", Identity: identity, Policy: policy, Resources: []controlpolicy.ApplicationResource{}, Recipient: legacy.Recipient().String(), Directory: filepath.Join(reference, "applications")},
			Exports: []appvalues.ApplicationExportProof{},
		},
		Before: identity, BeforeResources: []controlpolicy.ApplicationResource{}, ExpectedPolicy: policy, Policy: policy, CandidateGeneration: strings.Repeat("d", 32),
		BeforeImage: image, TargetImage: image, BeforeProgram: generation.ID, TargetProgram: generation.ID,
	}
	if !intent.Valid() {
		t.Fatal("recorded X25519 backup is no longer a valid restore source")
	}
	err = b.withApplicationRestore(t.Context(), &intent, func(context.Context, *lifecycle.OperationJournal, lifecycle.OperationRecord) error {
		t.Fatal("restore ran without a usable safety recipient")
		return nil
	})
	if !errors.Is(err, appvalues.ErrPostQuantumRecipient) || len(runner.snapshot()) != 0 {
		t.Fatal("restore admission", err)
	}
	hybrid, err := age.GenerateHybridIdentity()
	if err != nil {
		t.Fatal(err)
	}
	if err := b.ConfigureApplicationBackup(t.Context(), hybrid.Recipient().String()); err != nil {
		t.Fatal("refused restore still blocked a new recipient", err)
	}
}

func TestApplicationBackupConfigurationRequiresPostQuantumRecipient(t *testing.T) {
	hybrid, err := age.GenerateHybridIdentity()
	if err != nil {
		t.Fatal(err)
	}
	legacy, err := age.GenerateX25519Identity()
	if err != nil {
		t.Fatal(err)
	}
	postQuantum, x25519 := hybrid.Recipient().String(), legacy.Recipient().String()
	b, _, _ := composeBackendFixture(t)
	path := filepath.Join(b.root, "application-backup.json")
	unavailable := func(stage string) {
		t.Helper()
		_, err := b.applicationBackupRecipient()
		if !errors.Is(err, lifecycle.ErrApplicationBackup) || !errors.Is(err, appvalues.ErrPostQuantumRecipient) || !strings.Contains(err.Error(), "--application-backup-recipient") {
			t.Fatalf("%s: new backup recipient error = %v", stage, err)
		}
	}

	unavailable("unconfigured")
	if err := b.ConfigureApplicationBackup(context.Background(), x25519); !errors.Is(err, appvalues.ErrPostQuantumRecipient) {
		t.Fatal("configured a pre-quantum recipient", err)
	}
	// Recovering an older archive must not configure its recipient for new ones.
	if err := b.publishApplicationBackupRecipient(x25519, false); err != nil {
		t.Fatal("older archive recovery", err)
	}
	if _, err := os.Lstat(path); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("recovery promoted a recorded X25519 recipient", err)
	}

	// An upgraded host keeps its old file until the operator replaces it.
	if err := os.WriteFile(path, []byte(`{"recipient":"`+x25519+`"}`), 0600); err != nil {
		t.Fatal(err)
	}
	unavailable("upgraded")
	if err := b.publishApplicationBackupRecipient(postQuantum, false); err != nil {
		t.Fatal("recovery rejected an upgraded configuration", err)
	}
	unavailable("upgraded after recovery")
	if err := b.ConfigureApplicationBackup(context.Background(), postQuantum); err != nil {
		t.Fatal(err)
	}
	if got, err := b.applicationBackupRecipient(); err != nil || got != postQuantum {
		t.Fatal("post-quantum recipient was not configured", err)
	}
}
