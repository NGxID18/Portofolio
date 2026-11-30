package store

import (
	"context"
	"errors"
	"time"
)

// ErrNotFound is returned when a requested project or write-up does not exist.
var ErrNotFound = errors.New("record not found")

// ProjectHighlight captures a focused engineering capability inside a project.
type ProjectHighlight struct {
	Index       string
	Title       string
	Description string
}

// Project represents a portfolio engineering project.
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

// WriteupSection represents a structured section inside a technical write-up.
type WriteupSection struct {
	Heading string
	Body    string
	Code    string
}

// Writeup represents a technical article or homelab engineering note.
type Writeup struct {
	Slug        string
	Title       string
	Summary     string
	Category    string
	ReadTime    string
	PublishedAt string
	Tags        []string
	Sections    []WriteupSection
}

// ProjectStore reads portfolio projects (backed by seed data now, PostgreSQL 18 sqlc in Phase 4).
type ProjectStore interface {
	ListProjects(ctx context.Context) ([]Project, error)
	GetProjectBySlug(ctx context.Context, slug string) (Project, error)
}

// WriteupStore reads technical write-ups (backed by seed data now, PostgreSQL 18 sqlc in Phase 4).
type WriteupStore interface {
	ListWriteups(ctx context.Context) ([]Writeup, error)
	GetWriteupBySlug(ctx context.Context, slug string) (Writeup, error)
}

// Cache abstracts TTL key-value storage (in-memory default, optional Valkey 8 / Redis).
type Cache interface {
	Get(ctx context.Context, key string) ([]byte, bool, error)
	Set(ctx context.Context, key string, value []byte, ttl time.Duration) error
	Delete(ctx context.Context, key string) error
}

// RateLimiter abstracts per-key request throttling (in-memory default, optional Valkey 8 / Redis).
type RateLimiter interface {
	Allow(ctx context.Context, key string) (bool, error)
}

// ReadinessChecker checks whether a backing dependency is healthy for /readyz.
type ReadinessChecker interface {
	Name() string
	Ping(ctx context.Context) error
}
