package interfaces

import "github.com/tyzerrr/tmux-sessionizer/internal/adapter/config"

type Container interface {
	Env() config.Env
	Config() *config.Config
	SessionRepository() SessionRepository
	TmuxRepository() TmuxRepository
	FileIORepository() FileIORepository
}
