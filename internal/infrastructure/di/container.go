package di

import (
	"github.com/TlexCypher/my-tmux-sessionizer/internal/adapter/config"
	interfaces "github.com/TlexCypher/my-tmux-sessionizer/internal/usecase/interface"
)

type Container struct {
	env          config.Env
	config       *config.Config
	repositories *repositories
}

type repositories struct {
	SessionRepository interfaces.SessionRepository
	TmuxRepository    interfaces.TmuxRepository
	FileIORepository  interfaces.FileIORepository
}

func NewContainer(
	env config.Env,
	config *config.Config,
	sessionRepository interfaces.SessionRepository,
	tmuxRepository interfaces.TmuxRepository,
	fileIORepository interfaces.FileIORepository,
) *Container {
	return &Container{
		env:    env,
		config: config,
		repositories: &repositories{
			SessionRepository: sessionRepository,
			TmuxRepository:    tmuxRepository,
			FileIORepository:  fileIORepository,
		},
	}
}

func (c *Container) Env() config.Env {
	return c.env
}

func (c *Container) Config() *config.Config {
	return c.config
}

func (c *Container) SessionRepository() interfaces.SessionRepository {
	return c.repositories.SessionRepository
}

func (c *Container) TmuxRepository() interfaces.TmuxRepository {
	return c.repositories.TmuxRepository
}

func (c *Container) FileIORepository() interfaces.FileIORepository {
	return c.repositories.FileIORepository
}
