package store

import (
	"context"
	"sync"
	"time"
)

type cacheEntry struct {
	value     []byte
	expiresAt time.Time
}

// MemoryCache provides a zero-dependency in-memory TTL cache.
type MemoryCache struct {
	mu    sync.RWMutex
	items map[string]cacheEntry
}

// NewMemoryCache creates an empty MemoryCache.
func NewMemoryCache() *MemoryCache {
	return &MemoryCache{
		items: make(map[string]cacheEntry),
	}
}

func (c *MemoryCache) Get(_ context.Context, key string) ([]byte, bool, error) {
	now := time.Now()
	c.mu.RLock()
	entry, ok := c.items[key]
	c.mu.RUnlock()
	if !ok {
		return nil, false, nil
	}
	if !entry.expiresAt.IsZero() && now.After(entry.expiresAt) {
		c.mu.Lock()
		delete(c.items, key)
		c.mu.Unlock()
		return nil, false, nil
	}
	out := make([]byte, len(entry.value))
	copy(out, entry.value)
	return out, true, nil
}

func (c *MemoryCache) Set(_ context.Context, key string, value []byte, ttl time.Duration) error {
	cp := make([]byte, len(value))
	copy(cp, value)
	var exp time.Time
	if ttl > 0 {
		exp = time.Now().Add(ttl)
	}
	c.mu.Lock()
	c.items[key] = cacheEntry{value: cp, expiresAt: exp}
	c.mu.Unlock()
	return nil
}

func (c *MemoryCache) Delete(_ context.Context, key string) error {
	c.mu.Lock()
	delete(c.items, key)
	c.mu.Unlock()
	return nil
}

type bucket struct {
	count   int
	resetAt time.Time
}

// MemoryRateLimiter implements a fixed-window per-key rate limiter in memory.
type MemoryRateLimiter struct {
	mu      sync.Mutex
	limit   int
	window  time.Duration
	buckets map[string]bucket
	ops     int
}

// NewMemoryRateLimiter creates a fixed-window rate limiter allowing `limit` calls per `window`.
func NewMemoryRateLimiter(limit int, window time.Duration) *MemoryRateLimiter {
	return &MemoryRateLimiter{
		limit:   limit,
		window:  window,
		buckets: make(map[string]bucket),
	}
}

func (r *MemoryRateLimiter) Allow(_ context.Context, key string) (bool, error) {
	now := time.Now()
	r.mu.Lock()
	defer r.mu.Unlock()

	r.ops++
	if r.ops%256 == 0 {
		for k, b := range r.buckets {
			if now.After(b.resetAt) {
				delete(r.buckets, k)
			}
		}
	}

	b, ok := r.buckets[key]
	if !ok || now.After(b.resetAt) {
		r.buckets[key] = bucket{count: 1, resetAt: now.Add(r.window)}
		return true, nil
	}
	if b.count >= r.limit {
		return false, nil
	}
	b.count++
	r.buckets[key] = b
	return true, nil
}

// SeedContentStore provides initial GitHub projects until PostgreSQL 18 persistence is wired.
type SeedContentStore struct {
	projects []Project
}

// NewSeedContentStore returns seeded GitHub projects for @ngxid18.
func NewSeedContentStore() *SeedContentStore {
	return &SeedContentStore{
		projects: []Project{
			{
				Slug:         "btrfs-manager",
				Title:        "BTRFS Manager for Cockpit",
				Tagline:      "Native browser-based Btrfs filesystem management via Cockpit.",
				Summary:      "Cockpit plugin for Btrfs storage pools, subvolume CoW lifecycle, Snapper snapshots, and scrub/balance maintenance.",
				Architecture: "Built with Vanilla JS and PatternFly styling invoking Linux CLI utilities (btrfs-progs, snapper, wipefs) through Cockpit's native spawn API with zero external daemons.",
				RepoURL:      "https://github.com/NGxID18/btrfs-manager",
				Stack:        []string{"Linux", "Btrfs CoW", "Cockpit API", "Snapper", "Vanilla JS"},
				Featured:     true,
				Status:       "Active",
				Highlights: []ProjectHighlight{
					{Index: "01", Title: "Storage & RAID Profiles", Description: "Formats block devices into Single, DUP, and RAID 0/1/10 profiles with clean unmount teardown and wipefs cleanup."},
					{Index: "02", Title: "Subvolumes & Snapshots", Description: "Subvolume management with Copy-on-Write toggles, read-only locks, and Snapper snapshot rollbacks."},
					{Index: "03", Title: "Device Diagnostics", Description: "Disk I/O and checksum error tracking via btrfs device stats with missing-device recovery workflows."},
					{Index: "04", Title: "Pool Maintenance", Description: "Non-blocking scrub and balance operations with compression inspection (zstd, lzo)."},
				},
			},
			{
				Slug:         "ngxid18-portofolio",
				Title:        "NGxID18 Portfolio",
				Tagline:      "Minimalist Go + templ web application packaged as a distroless OCI image.",
				Summary:      "Static-binary Go web server with embedded Tailwind CSS v4 and strict TypeScript, built via GitHub Actions for Podman.",
				Architecture: "Go 1.26 chi router with //go:embed assets, compile-time templ views, strict CSP and HTTP timeouts, running as nonroot in distroless.",
				RepoURL:      "https://github.com/NGxID18/Portofolio",
				Stack:        []string{"Go", "templ", "Tailwind v4", "TypeScript", "Podman"},
				Featured:     false,
				Status:       "Active",
				Highlights: []ProjectHighlight{
					{Index: "01", Title: "Distroless Non-Root", Description: "Multi-stage Containerfile compiles a static CGO_ENABLED=0 binary into a ~10 MB image without shell or package manager."},
					{Index: "02", Title: "Hardened HTTP Server", Description: "Compile-time auto-escaped templ output, strict CSP headers, server timeouts, and zero directory listing."},
				},
			},
		},
	}
}

func (s *SeedContentStore) ListProjects(_ context.Context) ([]Project, error) {
	out := make([]Project, len(s.projects))
	copy(out, s.projects)
	return out, nil
}

func (s *SeedContentStore) GetProjectBySlug(_ context.Context, slug string) (Project, error) {
	for _, p := range s.projects {
		if p.Slug == slug {
			return p, nil
		}
	}
	return Project{}, ErrNotFound
}
