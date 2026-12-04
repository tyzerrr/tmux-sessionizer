package infrastructure

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/TlexCypher/my-tmux-sessionizer/internal/command"
	domain "github.com/TlexCypher/my-tmux-sessionizer/internal/domain"
	"github.com/TlexCypher/my-tmux-sessionizer/internal/types"
	"github.com/TlexCypher/my-tmux-sessionizer/internal/usecase/params"
)

type TmuxRepository struct{}

func NewTmuxRepository() *TmuxRepository {
	return &TmuxRepository{}
}

func (t *TmuxRepository) FindExistingSessions(ctx context.Context, p *params.FindExistingSessionsParams) (map[types.String]*domain.Session, error) {
	tmuxCmd := command.NewTmuxCommand(ctx, "list-sessions", "-F", "#{session_name}:#{session_path}")
	err := tmuxCmd.Run()
	if err != nil {
		return nil, fmt.Errorf("failed to gather existing tmux sessions with `tmux list-sessions -F '#{session_name}:#{session_path}'`: %w", err)
	}

	existingSessions := make(map[types.String]*domain.Session, 0)
	listSessions := types.NewString(tmuxCmd.OutBuf().String())
	splitCnt := 2

	itr := strings.SplitSeq(listSessions.Value(), "\n")
	for line := range itr {
		parts := strings.SplitN(line, ":", splitCnt)
		sessionName, projectPath := types.NewString(parts[0]), types.NewString(parts[1])
		existingSessions[projectPath] = domain.NewSession(sessionName, projectPath)
	}
	return existingSessions, nil
}

func (t *TmuxRepository) CreateAndAttach(ctx context.Context, p *params.CreateAndAttachParams) error {
	tmuxCmd := command.NewTmuxCommand(ctx, "new-session", "-s", p.Session.Name.Value(), "-c", p.Session.ProjectPath.Value())
	return tmuxCmd.Run()
}

func (t *TmuxRepository) Attach(ctx context.Context, p *params.AttachParams) error {
	tmuxCmd := command.NewTmuxCommand(ctx, "attach", "-t", p.Session.Name.Value())
	return tmuxCmd.Run()
}

func (t *TmuxRepository) SwitchClient(ctx context.Context, p *params.SwitchClientParams) error {
	tmuxCmd := command.NewTmuxCommand(ctx, "switch-client", "-t", p.SwitchTo.Name.Value())
	return tmuxCmd.Run()
}

func (t *TmuxRepository) SwitchToNewClient(ctx context.Context, p *params.SwitchToNewClientParams) error {
	tmuxCmd := command.NewTmuxCommand(ctx, "new-session", "-ds", p.SwitchTo.Name.Value(), "-c", p.SwitchTo.ProjectPath.Value())

	err := tmuxCmd.Run()
	if err != nil {
		return err
	}

	return t.SwitchClient(ctx, &params.SwitchClientParams{SwitchTo: p.SwitchTo})
}

func (t *TmuxRepository) Delete(ctx context.Context, p *params.DeleteParams) error {
	tmuxCmd := command.NewTmuxCommand(ctx, "kill-session", "-t", p.Session.Name.Value())
	return tmuxCmd.Run()
}

func (t *TmuxRepository) Rename(ctx context.Context, p *params.RenameParams) error {
	tmuxCmd := command.NewTmuxCommand(ctx, "rename-session", "-t", p.Session.Name.Value(), p.NewName.Value())
	return tmuxCmd.Run()
}

func (t *TmuxRepository) IsInSession(_ context.Context, _ *params.IsInSessionParams) bool {
	return os.Getenv("TMUX") != ""
}

func (t *TmuxRepository) HasSession(ctx context.Context, p *params.HasSessionParams) bool {
	if p.Session == nil {
		return false
	}

	tmuxCmd := command.NewTmuxCommand(ctx, "has-session", "-t", p.Session.Name.Value())

	return tmuxCmd.Run() == nil
}
