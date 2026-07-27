package params

import (
	"github.com/TlexCypher/my-tmux-sessionizer/internal/domain"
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

type IsInSessionParams struct{}

type HasSessionParams struct {
	Session *domain.Session
}
