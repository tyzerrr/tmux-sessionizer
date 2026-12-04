package handler

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/TlexCypher/my-tmux-sessionizer/internal/command"
	"github.com/TlexCypher/my-tmux-sessionizer/internal/domain"
	"github.com/TlexCypher/my-tmux-sessionizer/internal/types"
	interfaces "github.com/TlexCypher/my-tmux-sessionizer/internal/usecase/interface"
	"github.com/TlexCypher/my-tmux-sessionizer/internal/usecase/params"
	"github.com/TlexCypher/my-tmux-sessionizer/internal/validate"
	"golang.org/x/sync/errgroup"
)

type SessionHandler struct {
	container interfaces.Container
}

func NewSessionHandler(ctx context.Context, container interfaces.Container) interfaces.SessionHandler {
	return &SessionHandler{
		container: container,
	}
}

func (sh *SessionHandler) NewSession(ctx context.Context) error {
	/*build fzf input and build hashmap to retrieve filepath from entry's name.*/
	fzfCmd := command.NewFzfCommand(ctx)
	for _, project := range sh.container.Config().Projects {
		fzfCmd.InBuf().WriteString(project.Value() + "\n")
	}

	if err := fzfCmd.Run(); err != nil {
		return fmt.Errorf("failed to grab project path with fzf: %w", err)
	}

	rawPath := fzfCmd.OutBuf().String()
	session, err := sh.container.SessionRepository().Get(ctx, &params.GetSessionParams{RawPath: rawPath})
	// NOTE: if session is not found, create a new one.
	if err != nil {
		session, err := sh.container.SessionRepository().Create(
			ctx,
			&params.CreateSessionParams{
				RawPath:        rawPath,
				RawSessionName: rawPath,
			},
		)
		if err != nil {
			return err
		}
		if sh.container.TmuxRepository().IsInSession(ctx, &params.IsInSessionParams{}) {
			return sh.container.TmuxRepository().SwitchToNewClient(ctx, &params.SwitchToNewClientParams{SwitchTo: session})
		} else {
			return sh.container.TmuxRepository().CreateAndAttach(ctx, &params.CreateAndAttachParams{Session: session})
		}
	}

	if sh.container.TmuxRepository().IsInSession(ctx, &params.IsInSessionParams{}) {
		return sh.container.TmuxRepository().SwitchClient(ctx, &params.SwitchClientParams{SwitchTo: session})
	} else {
		return sh.container.TmuxRepository().Attach(ctx, &params.AttachParams{Session: session})
	}
}

func (sh *SessionHandler) GrabExistingSession(ctx context.Context) error {
	sessions := sh.container.SessionRepository().List(ctx, &params.ListSessionsParams{})
	fzfCmd := command.NewFzfCommand(ctx)

	for _, session := range sessions {
		fzfCmd.InBuf().WriteString(session.ProjectPath.Value() + "\n")
	}

	if err := fzfCmd.Run(); err != nil {
		return err
	}

	grabbed := fzfCmd.OutBuf().String()

	session, err := sh.container.SessionRepository().Get(ctx, &params.GetSessionParams{RawPath: grabbed})
	if err != nil {
		return err
	}

	if sh.container.TmuxRepository().IsInSession(ctx, &params.IsInSessionParams{}) {
		return sh.container.TmuxRepository().SwitchClient(ctx, &params.SwitchClientParams{SwitchTo: session})
	}

	return sh.container.TmuxRepository().Attach(ctx, &params.AttachParams{Session: session})
}

func (sh *SessionHandler) DeleteSessions(ctx context.Context) error {
	sessions := sh.container.SessionRepository().List(ctx, &params.ListSessionsParams{})
	fzfCmd := command.NewFzfCommand(ctx, "-m")

	for _, session := range sessions {
		fzfCmd.InBuf().WriteString(session.ProjectPath.Value() + "\n")
	}

	if err := fzfCmd.Run(); err != nil {
		return err
	}

	deletes := fzfCmd.OutBuf().String()
	// split all with "\n"
	ds := strings.Split(strings.TrimSuffix(deletes, "\n"), "\n")
	filtered := sh.container.SessionRepository().Filter(ctx, &params.FilterSessionsParams{RawPaths: ds})
	return deleteTmuxSessions(ctx, filtered, sh.container.TmuxRepository().Delete)
}

func (sh *SessionHandler) RenameSession(ctx context.Context) error {
	sessions := sh.container.SessionRepository().List(ctx, &params.ListSessionsParams{})
	fzfCmd := command.NewFzfCommand(ctx)

	for _, session := range sessions {
		fzfCmd.InBuf().WriteString(session.ProjectPath.Value() + "\n")
	}

	if err := fzfCmd.Run(); err != nil {
		return err
	}

	session, err := sh.container.SessionRepository().Get(ctx, &params.GetSessionParams{RawPath: fzfCmd.OutBuf().String()})
	if err != nil {
		return err
	}

	// stdout carries the JSON logs, so keep the interactive prompt on stderr.
	newName, err := readNewSessionName(os.Stdin, os.Stderr)
	if err != nil {
		return err
	}

	return renameTmuxSession(ctx, session, newName, sh.container.TmuxRepository().Rename)
}

func deleteTmuxSessions(
	ctx context.Context,
	sessions []*domain.Session,
	deleteSession func(context.Context, *params.DeleteParams) error,
) error {
	eg := new(errgroup.Group)
	for _, session := range sessions {
		eg.Go(func() error {
			return deleteSession(ctx, &params.DeleteParams{Session: session})
		})
	}
	return eg.Wait()
}

func renameTmuxSession(
	ctx context.Context,
	session *domain.Session,
	newName types.String,
	renameSession func(context.Context, *params.RenameParams) error,
) error {
	if err := validate.ValidateSessionName(newName); err != nil {
		return err
	}

	if err := renameSession(ctx, &params.RenameParams{Session: session, NewName: newName}); err != nil {
		return fmt.Errorf("failed to rename session %q to %q: %w", session.Name.Value(), newName.Value(), err)
	}
	return nil
}

func readNewSessionName(in io.Reader, out io.Writer) (types.String, error) {
	if _, err := fmt.Fprint(out, "New session name: "); err != nil {
		return types.String{}, fmt.Errorf("failed to write prompt: %w", err)
	}

	line, err := bufio.NewReader(in).ReadString('\n')
	switch {
	case err == nil:
		return types.NewString(line), nil
	case errors.Is(err, io.EOF) && line != "":
		// A final line without '\n' still counts as input.
		return types.NewString(line), nil
	case errors.Is(err, io.EOF):
		return types.String{}, fmt.Errorf("no new session name was entered: %w", err)
	default:
		return types.String{}, fmt.Errorf("failed to read new session name: %w", err)
	}
}
