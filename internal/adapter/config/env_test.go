package config

import (
	"log/slog"
	"testing"
)

func TestEnv_Set_WithNilMapInitializesStorage(t *testing.T) {
	t.Parallel()

	env := NewEnv(slog.New(slog.DiscardHandler), nil)

	env.Set("key", "value")

	got, err := env.Get("key")
	if err != nil {
		t.Fatalf("Get() failed: %v", err)
	}
	if got != "value" {
		t.Errorf("Get() = %q, want %q", got, "value")
	}
}

func TestEnv_Set_WithPointerToNilMapInitializesStorage(t *testing.T) {
	t.Parallel()

	env := NewEnv(slog.New(slog.DiscardHandler), new(map[string]string))

	env.Set("key", "value")

	got, err := env.Get("key")
	if err != nil {
		t.Fatalf("Get() failed: %v", err)
	}
	if got != "value" {
		t.Errorf("Get() = %q, want %q", got, "value")
	}
}
