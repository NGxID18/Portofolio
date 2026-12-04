package store

import (
	"context"
	"errors"
	"testing"
)

func TestSeedContentStore(t *testing.T) {
	ctx := context.Background()
	s := NewSeedContentStore()

	projects, err := s.ListProjects(ctx)
	if err != nil || len(projects) == 0 {
		t.Fatalf("expected seeded projects, got len=%d err=%v", len(projects), err)
	}
	if _, err := s.GetProjectBySlug(ctx, "btrfs-manager"); err != nil {
		t.Fatalf("expected btrfs-manager project, got err=%v", err)
	}
	if _, err := s.GetProjectBySlug(ctx, "does-not-exist"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}
