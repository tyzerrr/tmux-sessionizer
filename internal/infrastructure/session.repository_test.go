package infrastructure

import (
	"errors"
	"sort"
	"strings"
	"testing"

	"github.com/TlexCypher/my-tmux-sessionizer/internal/domain"
	"github.com/TlexCypher/my-tmux-sessionizer/internal/types"
	"github.com/TlexCypher/my-tmux-sessionizer/internal/usecase/params"
	"github.com/google/go-cmp/cmp"
)

// raw fzf output keeps the trailing newline, so several cases feed this form.
const project1RawInput = "/path/to/project1\n"

func TestSessionRepository_Create(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		sessionName string
		path        string
		want        *domain.Session
	}{
		{
			name:        "Create new session even for including newline characters",
			sessionName: project1RawInput,
			path:        project1RawInput,
			want: &domain.Session{
				Name:        types.NewString("/path/to/project1"),
				ProjectPath: types.NewString("/path/to/project1"),
			},
		},
		{
			name:        "Create new session with dot in name",
			sessionName: "/path/to/.config/tmux-sessionizer\n",
			path:        "/path/to/.config/tmux-sessionizer\n",
			want: &domain.Session{
				Name:        types.NewString("/path/to/_config/tmux-sessionizer"),
				ProjectPath: types.NewString("/path/to/.config/tmux-sessionizer"),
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

			got, err := sr.Create(ctx, &params.CreateSessionParams{
				RawSessionName: tt.sessionName,
				RawPath:        tt.path,
			})
			if err != nil {
				t.Fatalf("Create() failed: %v", err)
			}

			opts := []cmp.Option{
				cmp.Comparer(func(a, b domain.Session) bool {
					return a.Name.Value() == b.Name.Value() && a.ProjectPath.Value() == b.ProjectPath.Value()
				}),
			}

			if diff := cmp.Diff(tt.want, got, opts...); diff != "" {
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

	tests := []struct {
		name    string
		path    string
		want    *domain.Session
		wantErr error
	}{
		{
			name:    "Get existing session",
			path:    existingPath,
			want:    session,
			wantErr: nil,
		},
		{
			name:    "Get non-existing session",
			path:    nonExistingPath,
			want:    nil,
			wantErr: domain.ErrSessionNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ctx := t.Context()
			got, err := sr.Get(ctx, &params.GetSessionParams{
				RawPath: tt.path,
			})
			if !errors.Is(err, tt.wantErr) {
				t.Errorf("Get() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			opts := []cmp.Option{
				cmp.Comparer(func(a, b *domain.Session) bool {
					if a == nil || b == nil {
						return a == b
					}
					return a.Name.Value() == b.Name.Value() && a.ProjectPath.Value() == b.ProjectPath.Value()
				}),
			}

			if diff := cmp.Diff(tt.want, got, opts...); diff != "" {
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

			want := append([]*domain.Session{}, tt.want...)
			sort.Slice(want, func(i, j int) bool {
				return want[i].Name.Value() < want[j].Name.Value()
			})
			sort.Slice(got, func(i, j int) bool {
				return got[i].Name.Value() < got[j].Name.Value()
			})

			opts := []cmp.Option{
				cmp.Comparer(func(a, b *domain.Session) bool {
					return a.Name.Value() == b.Name.Value() && a.ProjectPath.Value() == b.ProjectPath.Value()
				}),
			}

			if diff := cmp.Diff(want, got, opts...); diff != "" {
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

	tests := []struct {
		name     string
		delete   []string
		wantErr  error
		wantLeft []string
	}{
		{
			name:     "delete a single session",
			delete:   []string{path1},
			wantErr:  nil,
			wantLeft: []string{path2, path3},
		},
		{
			name:     "delete multiple sessions at once",
			delete:   []string{path1, path3},
			wantErr:  nil,
			wantLeft: []string{path2},
		},
		{
			name:     "delete every session",
			delete:   []string{path1, path2, path3},
			wantErr:  nil,
			wantLeft: []string{},
		},
		{
			name:     "delete non-existing session returns ErrSessionNotFound",
			delete:   []string{"/path/to/nonexistent"},
			wantErr:  domain.ErrSessionNotFound,
			wantLeft: []string{path1, path2, path3},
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
			if !errors.Is(err, tt.wantErr) {
				t.Errorf("Delete() error = %v, wantErr %v", err, tt.wantErr)
			}
			got := make([]string, 0, len(sr.sessions))

			for _, s := range sr.sessions {
				got = append(got, s.ProjectPath.Value())
			}

			sort.Strings(got)

			want := append([]string{}, tt.wantLeft...)
			sort.Strings(want)

			if diff := cmp.Diff(want, got); diff != "" {
				t.Errorf("remaining sessions mismatch (-want +got):\n%s", diff)
			}
		})
	}
}
