package handler

import (
	"context"
	"sync"
	"testing"

	"github.com/TlexCypher/my-tmux-sessionizer/internal/domain"
	"github.com/TlexCypher/my-tmux-sessionizer/internal/types"
	"github.com/TlexCypher/my-tmux-sessionizer/internal/usecase/params"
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
