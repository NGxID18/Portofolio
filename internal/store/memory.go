package store

import "context"

// SeedContentStore provides GitHub projects in memory.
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
