package appvalues

import (
	"errors"

	"filippo.io/age"
)

// ErrPostQuantumRecipient names the only recipient type admitted for new
// application or source archives.
var ErrPostQuantumRecipient = errors.New("a post-quantum age recipient (age1pq1...) is required; create its identity with age-keygen -pq")

// PostQuantumRecipient accepts one canonical ML-KEM-768 + X25519 recipient.
// Every new operation and every encryption must use it.
func PostQuantumRecipient(value string) (*age.HybridRecipient, error) {
	r, err := age.ParseHybridRecipient(value)
	if err != nil || r.String() != value {
		return nil, ErrPostQuantumRecipient
	}
	return r, nil
}

// RecordedRecipient reports whether a persisted record names one canonical
// recipient. Releases through 0.2.23 recorded X25519 recipients; their journals
// and archives must stay readable, but never authorize a new encryption.
func RecordedRecipient(value string) bool {
	if _, err := PostQuantumRecipient(value); err == nil {
		return true
	}
	r, err := age.ParseX25519Recipient(value)
	return err == nil && r.String() == value
}
