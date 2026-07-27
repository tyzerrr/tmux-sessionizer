package interfaces

import "github.com/TlexCypher/my-tmux-sessionizer/internal/adapter/config"

type Container interface {
	Env() config.Env
	Config() *config.Config
	SessionRepository() SessionRepository
	TmuxRepository() TmuxRepository
	FileIORepository() FileIORepository
}
