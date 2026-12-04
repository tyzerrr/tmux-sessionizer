package interfaces

import "context"

type SessionHandler interface {
	NewSession(ctx context.Context) error
	GrabExistingSession(ctx context.Context) error
	DeleteSessions(ctx context.Context) error
	RenameSession(ctx context.Context) error
}
