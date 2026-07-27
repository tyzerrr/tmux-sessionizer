package interfaces

import (
	"context"

	"github.com/TlexCypher/my-tmux-sessionizer/internal/usecase/params"
)

type FileIORepository interface {
	ExpandTildeAsHomeDir(ctx context.Context, p *params.ExpandTildeAsHomeDirParams) (string, error)
	Exists(ctx context.Context, p *params.ExistsParams) error
}
