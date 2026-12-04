package params

import (
	"github.com/tyzerrr/tmux-sessionizer/internal/domain"
	"github.com/tyzerrr/tmux-sessionizer/internal/types"
)

type FindExistingSessionsParams struct{}

type CreateAndAttachParams struct {
	Session *domain.Session
}

type AttachParams struct {
	Session *domain.Session
}

type SwitchClientParams struct {
	SwitchTo *domain.Session
}

type SwitchToNewClientParams struct {
	SwitchTo *domain.Session
}

type DeleteParams struct {
	Session *domain.Session
}

type RenameParams struct {
	Session *domain.Session
	NewName types.String
}

type IsInSessionParams struct{}

type HasSessionParams struct {
	Session *domain.Session
}
