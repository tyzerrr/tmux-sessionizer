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

func TestDeleteTmuxSessions(t *testing.T) {
	t.Parallel()

	type result struct {
		DeleteCalls map[string]int
		Err         error
	}

	tests := []struct {
		name     string
		sessions []*domain.Session
		want     result
	}{
		{
			name: "Delete every session once",
			sessions: []*domain.Session{
				domain.NewSession(types.NewString("one"), types.NewString("/one")),
				domain.NewSession(types.NewString("two"), types.NewString("/two")),
			},
			want: result{DeleteCalls: map[string]int{"one": 1, "two": 1}, Err: nil},
		},
		{
			name:     "Delete nothing when there are no sessions",
			sessions: nil,
			want:     result{DeleteCalls: map[string]int{}, Err: nil},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			calls := make(map[string]int)
			var mu sync.Mutex

			err := deleteTmuxSessions(t.Context(), tt.sessions, func(_ context.Context, p *params.DeleteParams) error {
				mu.Lock()
				defer mu.Unlock()
				calls[p.Session.Name.Value()]++
				return nil
			})
			got := result{DeleteCalls: calls, Err: err}

			if diff := cmp.Diff(tt.want, got, cmpopts.EquateErrors()); diff != "" {
				t.Errorf("deleteTmuxSessions() mismatch (-want +got):\n%s", diff)
			}
		})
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
