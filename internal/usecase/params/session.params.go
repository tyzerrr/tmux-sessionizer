package params

type CreateSessionParams struct {
	RawSessionName string
	RawPath        string
}

type ListSessionsParams struct {
}

type FilterSessionsParams struct {
	RawPaths []string
}

type GetSessionParams struct {
	RawPath string
}

type DeleteSessionParams struct {
	RawPath string
}

type DeleteSessionsParams struct {
	RawPaths []string
}
