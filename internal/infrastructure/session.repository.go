package infrastructure

import (
	"context"

	"github.com/TlexCypher/my-tmux-sessionizer/internal/domain"
	"github.com/TlexCypher/my-tmux-sessionizer/internal/types"
	"github.com/TlexCypher/my-tmux-sessionizer/internal/usecase/params"
)

type SessionRepository struct {
	sessions    map[types.String]*domain.Session
	transformer *domain.Transformer
}

func NewSessionRepository(sessions map[types.String]*domain.Session, transformer *domain.Transformer) *SessionRepository {
	return &SessionRepository{
		sessions:    sessions,
		transformer: transformer,
	}
}

func (sr *SessionRepository) Create(ctx context.Context, p *params.CreateSessionParams) (*domain.Session, error) {
	transformed := sr.transformer.Transform(p.RawPath)
	sessionName, projectPath := types.NewString(transformed), types.NewString(p.RawPath)

	if _, exists := sr.sessions[projectPath]; !exists {
		sr.sessions[projectPath] = domain.NewSession(sessionName, projectPath)
	}

	return sr.sessions[projectPath], nil
}

func (sr *SessionRepository) List(ctx context.Context, _ *params.ListSessionsParams) (sessions []*domain.Session) {
	for _, v := range sr.sessions {
		sessions = append(sessions, v)
	}
	return sessions
}

func (sr *SessionRepository) Filter(ctx context.Context, p *params.FilterSessionsParams) (sessions []*domain.Session) {
	paths := make(map[string]struct{})
	for _, rp := range p.RawPaths {
		paths[rp] = struct{}{}
	}

	for _, v := range sr.sessions {
		if _, exists := paths[v.ProjectPath.Value()]; exists {
			sessions = append(sessions, v)
		}
	}
	return sessions
}

func (sr *SessionRepository) Get(ctx context.Context, p *params.GetSessionParams) (*domain.Session, error) {
	projectPath := types.NewString(p.RawPath)
	if session, exists := sr.sessions[projectPath]; exists {
		return session, nil
	}
	// TODO: Error handling and error code
	return nil, domain.ErrSessionNotFound
}

func (sr *SessionRepository) Delete(ctx context.Context, p *params.DeleteSessionsParams) error {
	for _, path := range p.RawPaths {
		if err := sr.deleteSession(ctx, &params.DeleteSessionParams{RawPath: path}); err != nil {
			return err
		}
	}
	return nil
}

func (sr *SessionRepository) deleteSession(_ context.Context, p *params.DeleteSessionParams) error {
	projectPath := types.NewString(p.RawPath)
	if _, exists := sr.sessions[projectPath]; !exists {
		return domain.ErrSessionNotFound
	}

	delete(sr.sessions, projectPath)
	return nil
}
