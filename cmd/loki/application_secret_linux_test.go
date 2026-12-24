//go:build linux

package main

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"loki/internal/host/lifecycle/compose"
)

func TestApplicationPolicyFailureShowsOnlyOperatorGuidance(t *testing.T) {
	refused := fmt.Errorf("private detail: %w", compose.ErrApplicationBackupRecipient)
	if message := applicationPolicyFailure(refused); !strings.Contains(message, "loki host backup --application-backup-recipient") || strings.Contains(message, "private detail") {
		t.Fatalf("recipient guidance = %q", message)
	}
	if message := applicationPolicyFailure(errors.New("private detail")); strings.Contains(message, "private detail") {
		t.Fatalf("private failure was exposed: %q", message)
	}
}
