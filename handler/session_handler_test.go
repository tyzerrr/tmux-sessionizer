package handler

import (
	"bytes"
	"context"
	"io"
	"strings"
	"sync"
	"testing"

	"github.com/TlexCypher/my-tmux-sessionizer/internal/domain"
	"github.com/TlexCypher/my-tmux-sessionizer/internal/types"
	"github.com/TlexCypher/my-tmux-sessionizer/internal/usecase/params"
	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
)

func TestDeleteTmuxSessions_DeletesEverySessionOnce(t *testing.T) {
	t.Parallel()

	sessions := []*domain.Session{
		domain.NewSession(types.NewString("one"), types.NewString("/one")),
		domain.NewSession(types.NewString("two"), types.NewString("/two")),
	}
	calls := make(map[string]int)
	var mu sync.Mutex

	err := deleteTmuxSessions(t.Context(), sessions, func(_ context.Context, p *params.DeleteParams) error {
		mu.Lock()
		defer mu.Unlock()
		calls[p.Session.Name.Value()]++
		return nil
	})
	if err != nil {
		t.Fatalf("deleteTmuxSessions() failed: %v", err)
	}

	for _, name := range []string{"one", "two"} {
		if calls[name] != 1 {
			t.Errorf("Delete(%q) called %d times, want 1", name, calls[name])
		}
	}
}

func TestDeleteTmuxSessions_WithNoSessionsReturnsNil(t *testing.T) {
	t.Parallel()

	err := deleteTmuxSessions(t.Context(), nil, func(_ context.Context, _ *params.DeleteParams) error {
		t.Fatal("Delete() must not be called")
		return nil
	})
	if err != nil {
		t.Errorf("deleteTmuxSessions() error = %v, want nil", err)
	}
}

func TestReadNewSessionName(t *testing.T) {
	t.Parallel()

	const wantPrompt = "New session name: "

	type result struct {
		Name   string
		Prompt string
		Err    error
	}

	tests := []struct {
		name  string
		input string
		want  result
	}{
		{
			name:  "Prompt and return trimmed name",
			input: "  new-name  \n",
			want:  result{Name: "new-name", Prompt: wantPrompt, Err: nil},
		},
		{
			name:  "Return name without trailing newline",
			input: "no-newline",
			want:  result{Name: "no-newline", Prompt: wantPrompt, Err: nil},
		},
		{
			name:  "Return EOF error when nothing was entered",
			input: "",
			want:  result{Name: "", Prompt: wantPrompt, Err: io.EOF},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			out := &bytes.Buffer{}
			name, err := readNewSessionName(strings.NewReader(tt.input), out)
			got := result{Name: name.Value(), Prompt: out.String(), Err: err}

			if diff := cmp.Diff(tt.want, got, cmpopts.EquateErrors()); diff != "" {
				t.Errorf("readNewSessionName(%q) mismatch (-want +got):\n%s", tt.input, diff)
			}
		})
	}
}
