package appvalues

import (
	"errors"
	"strings"
	"testing"

	"filippo.io/age"
)

func TestRecipientsSeparateNewEncryptionFromRecordedOperations(t *testing.T) {
	hybrid, err := age.GenerateHybridIdentity()
	if err != nil {
		t.Fatal(err)
	}
	legacy, err := age.GenerateX25519Identity()
	if err != nil {
		t.Fatal(err)
	}
	postQuantum, x25519 := hybrid.Recipient().String(), legacy.Recipient().String()
	for _, test := range []struct {
		name, value           string
		encryptable, recorded bool
	}{
		{"post-quantum", postQuantum, true, true},
		{"recorded-x25519", x25519, false, true},
		{"noncanonical-post-quantum", strings.ToUpper(postQuantum), false, false},
		{"noncanonical-x25519", strings.ToUpper(x25519), false, false},
		{"identity", hybrid.String(), false, false},
		{"padded", postQuantum + "\n", false, false},
		{"empty", "", false, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			r, err := PostQuantumRecipient(test.value)
			if (err == nil) != test.encryptable || err != nil && !errors.Is(err, ErrPostQuantumRecipient) {
				t.Fatalf("new recipient error = %v", err)
			}
			if err == nil && r.String() != test.value {
				t.Fatal("new recipient changed its canonical encoding")
			}
			if got := RecordedRecipient(test.value); got != test.recorded {
				t.Fatalf("recorded recipient = %t, want %t", got, test.recorded)
			}
		})
	}
}
