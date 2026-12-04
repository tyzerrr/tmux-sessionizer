package interfaces

import (
	"context"

	"github.com/tyzerrr/tmux-sessionizer/internal/domain"
	"github.com/tyzerrr/tmux-sessionizer/internal/types"
	"github.com/tyzerrr/tmux-sessionizer/internal/usecase/params"
)

type TmuxRepository interface {
	FindExistingSessions(ctx context.Context, p *params.FindExistingSessionsParams) (map[types.String]*domain.Session, error)
	CreateAndAttach(ctx context.Context, p *params.CreateAndAttachParams) error
	Attach(ctx context.Context, p *params.AttachParams) error
	SwitchClient(ctx context.Context, p *params.SwitchClientParams) error
	SwitchToNewClient(ctx context.Context, p *params.SwitchToNewClientParams) error
	Delete(ctx context.Context, p *params.DeleteParams) error
	Rename(ctx context.Context, p *params.RenameParams) error
	IsInSession(ctx context.Context, p *params.IsInSessionParams) bool
	HasSession(ctx context.Context, p *params.HasSessionParams) bool
}
