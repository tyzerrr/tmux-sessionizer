package infrastructure

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/TlexCypher/my-tmux-sessionizer/internal/usecase/params"
)

type FileIORepository struct{}

func NewFileIORepository() *FileIORepository {
	return &FileIORepository{}
}

func (fr *FileIORepository) ExpandTildeAsHomeDir(ctx context.Context, p *params.ExpandTildeAsHomeDirParams) (string, error) {
	path := p.Path
	if !strings.HasPrefix(path, "~") {
		return path, nil
	}

	trimmed := strings.TrimPrefix(path, "~")

	userHome, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}

	return filepath.Join(userHome, trimmed), nil
}

func (fr *FileIORepository) Exists(ctx context.Context, p *params.ExistsParams) error {
	_, err := os.Stat(p.Path)
	if errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("%s does not exist:%w", p.Path, err)
	}
	return nil
}
