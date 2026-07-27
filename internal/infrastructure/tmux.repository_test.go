package infrastructure

import (
	"testing"

	"github.com/TlexCypher/my-tmux-sessionizer/internal/usecase/params"
)

func TestTmuxRepository_IsInSession_WithTmuxEnvironmentReturnsTrue(t *testing.T) {
	t.Setenv("TMUX", "/tmp/tmux-501/default,123,0")

	repository := NewTmuxRepository()

	if !repository.IsInSession(t.Context(), &params.IsInSessionParams{}) {
		t.Error("IsInSession() = false, want true")
	}
}

func TestTmuxRepository_IsInSession_WithoutTmuxEnvironmentReturnsFalse(t *testing.T) {
	t.Setenv("TMUX", "")

	repository := NewTmuxRepository()

	if repository.IsInSession(t.Context(), &params.IsInSessionParams{}) {
		t.Error("IsInSession() = true, want false")
	}
}
