package store

import (
	"context"
	"errors"
)

// ErrNotFound is returned when a requested project does not exist.
var ErrNotFound = errors.New("record not found")

// ProjectHighlight captures a focused capability inside a project.
type ProjectHighlight struct {
	Index       string
	Title       string
	Description string
}

// Project represents a portfolio GitHub project.
type Project struct {
	Slug         string
	Title        string
	Tagline      string
	Summary      string
	Architecture string
	RepoURL      string
	LiveURL      string
	Stack        []string
	Highlights   []ProjectHighlight
	Featured     bool
	Status       string
}

// ProjectStore reads portfolio projects.
type ProjectStore interface {
	ListProjects(ctx context.Context) ([]Project, error)
	GetProjectBySlug(ctx context.Context, slug string) (Project, error)
}

// ReadinessChecker checks whether a backing dependency is healthy for /readyz.
type ReadinessChecker interface {
	Name() string
	Ping(ctx context.Context) error
}
