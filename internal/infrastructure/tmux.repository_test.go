package infrastructure

import (
	"testing"

	"github.com/TlexCypher/my-tmux-sessionizer/internal/usecase/params"
	"github.com/google/go-cmp/cmp"
)

func TestTmuxRepository_IsInSession(t *testing.T) {
	tests := []struct {
		name    string
		tmuxEnv string
		want    bool
	}{
		{
			name:    "Return true inside tmux",
			tmuxEnv: "/tmp/tmux-501/default,123,0",
			want:    true,
		},
		{
			name:    "Return false outside tmux",
			tmuxEnv: "",
			want:    false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("TMUX", tt.tmuxEnv)

			repository := NewTmuxRepository()

			got := repository.IsInSession(t.Context(), &params.IsInSessionParams{})

			if diff := cmp.Diff(tt.want, got); diff != "" {
				t.Errorf("IsInSession() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}
