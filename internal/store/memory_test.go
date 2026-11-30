package store

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestMemoryCacheTTL(t *testing.T) {
	ctx := context.Background()
	cache := NewMemoryCache()

	if err := cache.Set(ctx, "k1", []byte("hello"), 25*time.Millisecond); err != nil {
		t.Fatalf("Set failed: %v", err)
	}
	got, ok, err := cache.Get(ctx, "k1")
	if err != nil || !ok || string(got) != "hello" {
		t.Fatalf("Get = (%q, %v, %v), want (hello, true, nil)", got, ok, err)
	}

	time.Sleep(35 * time.Millisecond)
	if _, ok, _ := cache.Get(ctx, "k1"); ok {
		t.Fatal("expected expired key to miss cache")
	}
}

func TestMemoryRateLimiter(t *testing.T) {
	ctx := context.Background()
	rl := NewMemoryRateLimiter(2, 50*time.Millisecond)

	for i := range 2 {
		ok, err := rl.Allow(ctx, "10.0.0.1")
		if err != nil || !ok {
			t.Fatalf("request %d should be allowed: ok=%v err=%v", i+1, ok, err)
		}
	}
	if ok, _ := rl.Allow(ctx, "10.0.0.1"); ok {
		t.Fatal("3rd request within window should be rejected")
	}
	if ok, _ := rl.Allow(ctx, "10.0.0.2"); !ok {
		t.Fatal("different key should have independent bucket")
	}
}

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

	writeups, err := s.ListWriteups(ctx)
	if err != nil || len(writeups) == 0 {
		t.Fatalf("expected seeded writeups, got len=%d err=%v", len(writeups), err)
	}
}
