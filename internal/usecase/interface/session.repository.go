package interfaces

import (
	"context"

	"github.com/TlexCypher/my-tmux-sessionizer/internal/domain"
	"github.com/TlexCypher/my-tmux-sessionizer/internal/usecase/params"
)

type SessionRepository interface {
	Create(ctx context.Context, p *params.CreateSessionParams) (*domain.Session, error)
	List(ctx context.Context, p *params.ListSessionsParams) (sessions []*domain.Session)
	Filter(ctx context.Context, p *params.FilterSessionsParams) (sessions []*domain.Session)
	Get(ctx context.Context, p *params.GetSessionParams) (*domain.Session, error)
}
