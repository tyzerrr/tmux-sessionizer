package interfaces

import (
	"context"

	"github.com/tyzerrr/tmux-sessionizer/internal/usecase/params"
)

type FileIORepository interface {
	ExpandTildeAsHomeDir(ctx context.Context, p *params.ExpandTildeAsHomeDirParams) (string, error)
	Exists(ctx context.Context, p *params.ExistsParams) error
}
