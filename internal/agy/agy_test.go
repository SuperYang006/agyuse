package agy

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"
)

func TestEmail(t *testing.T) {
	payload := base64.RawURLEncoding.EncodeToString([]byte(`{"email":"a@x.com"}`))
	cases := map[string]Credential{
		"id_token_email": Credential(`{"token":{},"id_token_email":"a@x.com"}`),
		"id_token":       Credential(`{"token":{},"id_token":"h.` + payload + `.s"}`),
	}
	for name, c := range cases {
		if got, err := Email(c); err != nil || got != "a@x.com" {
			t.Errorf("%s: got %q, %v", name, got, err)
		}
	}
	if _, err := Email(Credential(`{"token":{}}`)); err == nil {
		t.Error("expected an error for a credential without an email")
	}
}

func TestNonInteractiveEnv(t *testing.T) {
	got := nonInteractiveEnv([]string{"PATH=/bin", "SSH_CONNECTION="})
	var sshVals []string
	for _, kv := range got {
		if k, v, ok := strings.Cut(kv, "="); ok && strings.EqualFold(k, "SSH_CONNECTION") {
			sshVals = append(sshVals, v)
		}
	}
	if len(sshVals) != 1 || sshVals[0] != "1" {
		t.Fatalf("got SSH_CONNECTION=%v, want [1]", sshVals)
	}

	preserved := nonInteractiveEnv([]string{"ssh_connection=10.0.0.1 1 10.0.0.2 22"})
	if len(preserved) != 1 || preserved[0] != "ssh_connection=10.0.0.1 1 10.0.0.2 22" {
		t.Fatalf("existing SSH_CONNECTION was not preserved: %v", preserved)
	}
}

func TestQueryUsageAbortsAuthPrompt(t *testing.T) {
	t.Setenv("AGYUSE_TEST_HELPER", "auth-prompt")
	t.Setenv("SSH_CONNECTION", "")
	start := time.Now()
	_, err := queryUsage(context.Background(), os.Args[0], "-test.run=^TestHelperProcess$")
	if !errors.Is(err, ErrAuthRequired) {
		t.Fatalf("got err=%v, want ErrAuthRequired", err)
	}
	if elapsed := time.Since(start); elapsed > 5*time.Second {
		t.Fatalf("auth prompt abort took %v, expected fast cancellation", elapsed)
	}
}

func TestQueryUsageParsesBuckets(t *testing.T) {
	t.Setenv("AGYUSE_TEST_HELPER", "ok")
	t.Setenv("SSH_CONNECTION", "")
	buckets, err := queryUsage(context.Background(), os.Args[0], "-test.run=^TestHelperProcess$")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if b, ok := buckets["gemini-5h"]; !ok || b.RemainingFraction != 0.75 {
		t.Fatalf("unexpected buckets: %+v", buckets)
	}
}

func TestQueryUsageRespectsContextCancel(t *testing.T) {
	t.Setenv("AGYUSE_TEST_HELPER", "hang")
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	start := time.Now()
	_, err := queryUsage(ctx, os.Args[0], "-test.run=^TestHelperProcess$")
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("got err=%v, want DeadlineExceeded", err)
	}
	if elapsed := time.Since(start); elapsed > 5*time.Second {
		t.Fatalf("cancel took %v, expected prompt termination", elapsed)
	}
}

func TestHelperProcess(t *testing.T) {
	mode := os.Getenv("AGYUSE_TEST_HELPER")
	if mode == "" {
		return
	}
	if os.Getenv("SSH_CONNECTION") == "" {
		fmt.Fprintln(os.Stderr, "missing SSH_CONNECTION")
		os.Exit(2)
	}
	switch mode {
	case "auth-prompt":
		// Write >4KB of noise first, then split the auth prompt across writes.
		fmt.Fprint(os.Stderr, strings.Repeat("x", 5000))
		fmt.Fprint(os.Stderr, "Authentication ")
		fmt.Fprintln(os.Stderr, "required. Please visit the URL to log in:")
		time.Sleep(30 * time.Second)
	case "ok":
		fmt.Print(`{"status":"SUCCESS","command":{"data":{"groups":[{"buckets":[{"id":"gemini-5h","remaining_fraction":0.75,"reset_time":"2026-11-29T05:00:00Z"}]}]}}}`)
		os.Exit(0)
	case "hang":
		time.Sleep(30 * time.Second)
	}
	os.Exit(1)
}
