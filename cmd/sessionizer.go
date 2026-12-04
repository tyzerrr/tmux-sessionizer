package cmd

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"

	"github.com/tyzerrr/tmux-sessionizer/handler"
	"github.com/tyzerrr/tmux-sessionizer/internal/adapter/config"
	"github.com/tyzerrr/tmux-sessionizer/internal/adapter/config/configparser"
	"github.com/tyzerrr/tmux-sessionizer/internal/domain"
	"github.com/tyzerrr/tmux-sessionizer/internal/infrastructure"
	"github.com/tyzerrr/tmux-sessionizer/internal/infrastructure/di"
	"github.com/tyzerrr/tmux-sessionizer/internal/types"
	interfaces "github.com/tyzerrr/tmux-sessionizer/internal/usecase/interface"
	"github.com/tyzerrr/tmux-sessionizer/internal/usecase/params"
	"github.com/tyzerrr/tmux-sessionizer/internal/validate"
	"github.com/urfave/cli/v3"
)

const (
	ExitCodeOK int = iota
	ExitCodeError
)

const (
	configFile       = "~/.tmux-sessionizer"
	configFileEnvKey = "__TMUX_SESSIONIZER_CONFIG_FILE__"
)

const (
	CommandName  = "tmux-sessionizer"
	CommandUsage = "tmux session manager"
)

var (
	ErrNoSuchCmd = errors.New("no such command")
)

func Core(ctx context.Context) int {
	cmd := newCmd(buildContainer)

	err := cmd.Run(ctx, os.Args)
	if err != nil {
		fmt.Println(err)
		return ExitCodeError
	}

	return ExitCodeOK
}

// containerFactory builds the DI container lazily, so tests can run the real command tree with a test container.
type containerFactory func(context.Context) (interfaces.Container, error)

func newCmd(newContainer containerFactory) *cli.Command {
	return &cli.Command{
		Name:  CommandName,
		Usage: CommandUsage,
		Action: func(ctx context.Context, cmd *cli.Command) error {
			container, err := newContainer(ctx)
			if err != nil {
				return err
			}
			return runWithHandler(ctx, cmd, container)
		},
	}
}

func buildContainer(ctx context.Context) (interfaces.Container, error) {
	// logger
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	// setup repositories
	tmuxRepository := infrastructure.NewTmuxRepository()
	sessions := loadExistingSessions(ctx, tmuxRepository.FindExistingSessions)
	transformer := domain.NewTransformer().WithRule(
		domain.NewTransformRule(
			func(in string) string { return strings.ReplaceAll(in, ".", "_") },
			func(in string) string { return strings.ReplaceAll(in, "_", ".") },
		),
	)
	sessionRepository := infrastructure.NewSessionRepository(sessions, transformer)
	fileIORepository := infrastructure.NewFileIORepository()

	// setup env
	env := config.NewEnv(logger, nil)
	configFile, err := fileIORepository.ExpandTildeAsHomeDir(ctx, &params.ExpandTildeAsHomeDirParams{Path: configFile})
	if err != nil {
		return nil, err
	}
	configFileAbs, err := filepath.Abs(configFile)
	if err != nil {
		return nil, err
	}
	env.Set(configFileEnvKey, configFileAbs)

	// setup config parser
	configParser := configparser.NewConfigParser(fileIORepository, env)
	parsedConfig, err := loadConfig(ctx, configFileAbs, func(ctx context.Context) (*config.Config, error) {
		return configParser.ReadConfig(ctx, configFileEnvKey)
	})
	if err != nil {
		return nil, err
	}

	// setup container
	return di.NewContainer(
		env,
		parsedConfig,
		sessionRepository,
		tmuxRepository,
		fileIORepository,
	), nil
}

type findExistingSessionsFunc func(
	context.Context,
	*params.FindExistingSessionsParams,
) (map[types.String]*domain.Session, error)

func loadExistingSessions(ctx context.Context, findExistingSessions findExistingSessionsFunc) map[types.String]*domain.Session {
	sessions, err := findExistingSessions(ctx, &params.FindExistingSessionsParams{})
	if err != nil {
		return make(map[types.String]*domain.Session)
	}
	return sessions
}

func loadConfig(
	ctx context.Context,
	configFileAbs string,
	readConfig func(context.Context) (*config.Config, error),
) (*config.Config, error) {
	if err := validate.ValidateConfig(configFileAbs); err != nil {
		return nil, fmt.Errorf("failed to validate config file: %w", err)
	}
	return readConfig(ctx)
}

func runWithHandler(
	ctx context.Context,
	cmd *cli.Command,
	container interfaces.Container,
) error {
	sh := handler.NewSessionHandler(ctx, container)
	subcommands := map[string]func(context.Context) error{
		"list":   sh.GrabExistingSession,
		"delete": sh.DeleteSessions,
		"rename": sh.RenameSession,
	}

	args := cmd.Args().Slice()
	if len(args) == 0 {
		return sh.NewSession(ctx)
	}

	subcommand, ok := subcommands[args[0]]
	if !ok || len(args) > 1 {
		return ErrNoSuchCmd
	}
	return subcommand(ctx)
}
