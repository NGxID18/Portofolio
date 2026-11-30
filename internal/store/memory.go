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

// SeedContentStore provides initial portfolio projects and write-ups until PostgreSQL 18 CMS is wired.
type SeedContentStore struct {
	projects []Project
	writeups []Writeup
}

// NewSeedContentStore returns default seeded projects and write-ups for @ngxid18.
func NewSeedContentStore() *SeedContentStore {
	return &SeedContentStore{
		projects: []Project{
			{
				Slug:         "btrfs-manager",
				Title:        "BTRFS Manager for Cockpit",
				Tagline:      "Native browser-based Btrfs filesystem orchestration via Cockpit's spawn API.",
				Summary:      "Zero-NPM Cockpit extension delivering enterprise Btrfs pool creation, subvolume CoW lifecycle, Snapper rollback workflows, and non-blocking scrub/balance monitoring directly inside Cockpit.",
				Architecture: "Built with Vanilla JS and PatternFly styling communicating directly with Linux CLI utilities (btrfs-progs, snapper, wipefs) through Cockpit's native spawn API—zero external background daemons.",
				RepoURL:      "https://github.com/NGxID18/btrfs-manager",
				Stack:        []string{"Linux Kernel", "Btrfs CoW", "Cockpit API", "Snapper", "Vanilla JS (Zero-NPM)"},
				Featured:     true,
				Status:       "Active",
				Highlights: []ProjectHighlight{
					{Index: "01", Title: "Storage & RAID Orchestration", Description: "Formats raw block devices into Single, DUP, and RAID 0/1/10 profiles with automated unmount teardown and wipefs signature cleanup."},
					{Index: "02", Title: "Subvolumes & CoW Snapshots", Description: "Subvolume lifecycle management with Copy-on-Write toggles, read-only locks, and Snapper snapshot rollbacks."},
					{Index: "03", Title: "Hardware Diagnostics & Telemetry", Description: "Real-time disk I/O and checksum corruption tracking via btrfs device stats with missing-device recovery workflows."},
					{Index: "04", Title: "Maintenance Operations", Description: "Non-blocking balance and scrub operations with live progress indicators and transparent compression discovery (zstd, lzo)."},
				},
			},
			{
				Slug:         "ngxid18-portofolio",
				Title:        "Rootless Go Portfolio Platform",
				Tagline:      "Single-binary Go + templ + HTMX web platform packaged in distroless OCI containers.",
				Summary:      "Security-first portfolio and write-up engine engineered for low-footprint rootless Podman deployments behind HTTPS reverse proxies with zero runtime Node.js dependencies.",
				Architecture: "Go 1.24+ chi router with //go:embed static assets, compile-time templ components, cgroups v2 telemetry reader, and interface-driven storage ready for PostgreSQL 18 and optional Valkey 8.",
				RepoURL:      "https://github.com/NGxID18/Portofolio",
				Stack:        []string{"Go 1.24+", "templ", "HTMX", "Tailwind v4", "Podman / Distroless"},
				Featured:     false,
				Status:       "In Progress",
				Highlights: []ProjectHighlight{
					{Index: "01", Title: "Zero-Shell Distroless Runtime", Description: "Multi-stage Containerfile outputs a static CGO_ENABLED=0 binary running as nonroot in ~15 MB."},
					{Index: "02", Title: "Strict XSS & Header Hardening", Description: "Compile-time templ auto-escaping, strict CSP, server timeouts, MaxBytesReader, and zero raw HTML string formatting."},
				},
			},
		},
		writeups: []Writeup{
			{
				Slug:        "rootless-podman-cockpit-pod",
				Title:       "Running PostgreSQL 18 + Go Apps Inside One Rootless Pod",
				Summary:     "Why binding database containers to Pod-local 127.0.0.1 inside cockpit-podman eliminates host port exposure and simplifies reverse-proxy TLS.",
				Category:    "Containers & Infra",
				ReadTime:    "4 min read",
				PublishedAt: "2026-11-29",
				Tags:        []string{"Podman", "PostgreSQL 18", "cockpit-podman", "Distroless"},
				Sections: []WriteupSection{
					{
						Heading: "Why a Single Rootless Pod?",
						Body:    "All containers inside a Podman Pod share the same network namespace. The Go application connects to PostgreSQL 18 and optional Valkey over 127.0.0.1 while only port 8080 is bound to host loopback for Caddy or Nginx.",
					},
					{
						Heading: "PostgreSQL 18 Volume Mount Breaking Change",
						Body:    "Starting with PostgreSQL 18, PGDATA moved to /var/lib/postgresql/18/docker. Always mount persistent volumes to /var/lib/postgresql rather than legacy /var/lib/postgresql/data paths.",
						Code:    "volumes:\n  - pgdata_18:/var/lib/postgresql",
					},
				},
			},
			{
				Slug:        "btrfs-cow-snapshots-homelab",
				Title:       "Designing Resilient Btrfs Subvolumes for LXC & VM Storage",
				Summary:     "Practical subvolume layout separating OS roots, container layers, and database volumes with nodatacow rules and Snapper timelines.",
				Category:    "Storage & Linux",
				ReadTime:    "5 min read",
				PublishedAt: "2026-11-20",
				Tags:        []string{"Btrfs", "Snapper", "Linux", "Storage"},
				Sections: []WriteupSection{
					{
						Heading: "Separate Volatile Data from Snapshot Roots",
						Body:    "Keeping /var/log and database data directories on dedicated subvolumes prevents rollback operations from discarding critical telemetry or corrupting write-heavy workloads.",
					},
					{
						Heading: "Verify Scrub & Device Stats Regularly",
						Body:    "Checksum verification only protects you if scrubs run on schedule and hardware errors are surfaced early before silent bit-rot spreads across mirrors.",
						Code:    "btrfs scrub start -B /mnt/pool && btrfs device stats /mnt/pool",
					},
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

func (s *SeedContentStore) ListWriteups(_ context.Context) ([]Writeup, error) {
	out := make([]Writeup, len(s.writeups))
	copy(out, s.writeups)
	return out, nil
}

func (s *SeedContentStore) GetWriteupBySlug(_ context.Context, slug string) (Writeup, error) {
	for _, w := range s.writeups {
		if w.Slug == slug {
			return w, nil
		}
	}
	return Writeup{}, ErrNotFound
}
