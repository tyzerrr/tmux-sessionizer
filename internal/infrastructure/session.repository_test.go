package infrastructure

import (
	"strings"
	"testing"

	"github.com/TlexCypher/my-tmux-sessionizer/internal/domain"
	"github.com/TlexCypher/my-tmux-sessionizer/internal/types"
	"github.com/TlexCypher/my-tmux-sessionizer/internal/usecase/params"
	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
	"github.com/samber/lo"
)

// raw fzf output keeps the trailing newline, so several cases feed this form.
const project1RawInput = "/path/to/project1\n"

// types.String hides its value in an unexported field, so cmp can't compare it structurally.
//
//nolint:gochecknoglobals // shared, immutable cmp option.
var cmpTypesString = cmp.Comparer(func(a, b types.String) bool { return a.Value() == b.Value() })

func TestSessionRepository_Create(t *testing.T) {
	t.Parallel()

	type result struct {
		Session *domain.Session
		Err     error
	}

	tests := []struct {
		name        string
		sessionName string
		path        string
		want        result
	}{
		{
			name:        "Create new session even for including newline characters",
			sessionName: project1RawInput,
			path:        project1RawInput,
			want: result{
				Session: &domain.Session{
					Name:        types.NewString("/path/to/project1"),
					ProjectPath: types.NewString("/path/to/project1"),
				},
				Err: nil,
			},
		},
		{
			name:        "Create new session with dot in name",
			sessionName: "/path/to/.config/tmux-sessionizer\n",
			path:        "/path/to/.config/tmux-sessionizer\n",
			want: result{
				Session: &domain.Session{
					Name:        types.NewString("/path/to/_config/tmux-sessionizer"),
					ProjectPath: types.NewString("/path/to/.config/tmux-sessionizer"),
				},
				Err: nil,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ctx := t.Context()

			sessionNameTransformer := domain.NewTransformer().WithRule(
				domain.NewTransformRule(
					func(in string) string { return strings.ReplaceAll(in, ".", "_") },
					func(in string) string { return strings.ReplaceAll(in, "_", ".") },
				),
				domain.NewTransformRule(
					func(in string) string { return strings.ReplaceAll(in, ":", ";") },
					func(in string) string { return strings.ReplaceAll(in, ";", ":") },
				),
			)

			sr := &SessionRepository{
				sessions:    make(map[types.String]*domain.Session),
				transformer: sessionNameTransformer,
			}

			session, err := sr.Create(ctx, &params.CreateSessionParams{
				RawSessionName: tt.sessionName,
				RawPath:        tt.path,
			})
			got := result{Session: session, Err: err}

			if diff := cmp.Diff(tt.want, got, cmpTypesString, cmpopts.EquateErrors()); diff != "" {
				t.Errorf("Create() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestSessionRepository_Get(t *testing.T) {
	t.Parallel()

	const existingPath = "/path/to/existing/project"
	const nonExistingPath = "/path/to/non/existing/project"

	session := &domain.Session{
		Name:        types.NewString(existingPath),
		ProjectPath: types.NewString(existingPath),
	}

	sr := &SessionRepository{
		sessions: map[types.String]*domain.Session{
			types.NewString(existingPath): session,
		},
		transformer: domain.NewTransformer(),
	}

	type result struct {
		Session *domain.Session
		Err     error
	}

	tests := []struct {
		name string
		path string
		want result
	}{
		{
			name: "Get existing session",
			path: existingPath,
			want: result{Session: session, Err: nil},
		},
		{
			name: "Get non-existing session",
			path: nonExistingPath,
			want: result{Session: nil, Err: domain.ErrSessionNotFound},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ctx := t.Context()

			session, err := sr.Get(ctx, &params.GetSessionParams{
				RawPath: tt.path,
			})
			got := result{Session: session, Err: err}

			if diff := cmp.Diff(tt.want, got, cmpTypesString, cmpopts.EquateErrors()); diff != "" {
				t.Errorf("Get() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestSessionRepository_List(t *testing.T) {
	t.Parallel()

	session1 := &domain.Session{Name: types.NewString("project1"), ProjectPath: types.NewString("/path/to/project1")}
	session2 := &domain.Session{Name: types.NewString("project2"), ProjectPath: types.NewString("/path/to/project2")}
	session3 := &domain.Session{Name: types.NewString("project3"), ProjectPath: types.NewString("/path/to/project3")}

	sr := &SessionRepository{
		sessions: map[types.String]*domain.Session{
			types.NewString("/path/to/project1"): session1,
			types.NewString("/path/to/project2"): session2,
			types.NewString("/path/to/project3"): session3,
		},
		transformer: domain.NewTransformer(),
	}

	tests := []struct {
		name string
		want []*domain.Session
	}{
		{
			name: "List all sessions",
			want: []*domain.Session{session1, session2, session3},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ctx := t.Context()

			got := sr.List(ctx, &params.ListSessionsParams{})

			// List iterates a map, so its order is unspecified.
			sortByName := cmpopts.SortSlices(func(a, b *domain.Session) bool { return a.Name.Value() < b.Name.Value() })
			if diff := cmp.Diff(tt.want, got, cmpTypesString, sortByName); diff != "" {
				t.Errorf("List() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestSessionRepository_Delete(t *testing.T) {
	t.Parallel()

	const (
		path1 = "/path/to/project1"
		path2 = "/path/to/project2"
		path3 = "/path/to/project3"
	)

	type result struct {
		Err  error
		Left []string
	}

	tests := []struct {
		name   string
		delete []string
		want   result
	}{
		{
			name:   "delete a single session",
			delete: []string{path1},
			want:   result{Err: nil, Left: []string{path2, path3}},
		},
		{
			name:   "delete multiple sessions at once",
			delete: []string{path1, path3},
			want:   result{Err: nil, Left: []string{path2}},
		},
		{
			name:   "delete every session",
			delete: []string{path1, path2, path3},
			want:   result{Err: nil, Left: []string{}},
		},
		{
			name:   "delete non-existing session returns ErrSessionNotFound",
			delete: []string{"/path/to/nonexistent"},
			want:   result{Err: domain.ErrSessionNotFound, Left: []string{path1, path2, path3}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ctx := t.Context()

			sr := &SessionRepository{
				sessions: map[types.String]*domain.Session{
					types.NewString(path1): {Name: types.NewString("project1"), ProjectPath: types.NewString(path1)},
					types.NewString(path2): {Name: types.NewString("project2"), ProjectPath: types.NewString(path2)},
					types.NewString(path3): {Name: types.NewString("project3"), ProjectPath: types.NewString(path3)},
				},
				transformer: domain.NewTransformer(),
			}

			err := sr.Delete(ctx, &params.DeleteSessionsParams{
				RawPaths: tt.delete,
			})
			left := lo.MapToSlice(sr.sessions, func(_ types.String, s *domain.Session) string { return s.ProjectPath.Value() })
			got := result{Err: err, Left: left}

			// remaining sessions come from a map, so their order is unspecified.
			sortStrings := cmpopts.SortSlices(func(a, b string) bool { return a < b })
			if diff := cmp.Diff(tt.want, got, cmpopts.EquateErrors(), cmpopts.EquateEmpty(), sortStrings); diff != "" {
				t.Errorf("Delete() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}
