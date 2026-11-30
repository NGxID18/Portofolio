package handler

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/NGxID18/Portofolio/web/components"
)

const maxCLICommandLen = 64

func (h *Handler) handleCLI(w http.ResponseWriter, r *http.Request) {
	rawCmd := strings.TrimSpace(r.URL.Query().Get("cmd"))
	if len(rawCmd) > maxCLICommandLen {
		rawCmd = rawCmd[:maxCLICommandLen]
	}

	normalized := strings.ToLower(rawCmd)
	res := h.evaluateCLICommand(r, normalized)
	h.render(w, r, http.StatusOK, components.CLIEntry(rawCmd, res))
}

func (h *Handler) evaluateCLICommand(r *http.Request, cmd string) components.CLIResult {
	switch cmd {
	case "", "help":
		return components.CLIResult{
			Heading: "Available Commands",
			Lines: []components.CLILine{
				{Label: "fastfetch", Value: "Live container/host telemetry", Tone: "amber"},
				{Label: "whoami", Value: "Engineer profile & core focus", Tone: "amber"},
				{Label: "uname -a", Value: "Kernel & architecture summary", Tone: "amber"},
				{Label: "uptime", Value: "Real uptime & /proc/loadavg metrics", Tone: "amber"},
				{Label: "projects", Value: "List engineering projects", Tone: "amber"},
				{Label: "writeups", Value: "List infrastructure notes", Tone: "amber"},
				{Label: "skills", Value: "Core systems & security stack", Tone: "amber"},
				{Label: "contact", Value: "Verified contact channels", Tone: "amber"},
				{Label: "clear", Value: "Clear terminal output buffer", Tone: "amber"},
			},
		}

	case "fastfetch", "neofetch":
		snap := h.telemetry.Snapshot()
		return components.CLIResult{
			Heading: snap.Host,
			Lines: []components.CLILine{
				{Label: "OS", Value: snap.OS, Tone: "amber"},
				{Label: "Kernel", Value: fmt.Sprintf("%s (%s)", snap.Kernel, snap.Architecture), Tone: "lilac"},
				{Label: "CPU", Value: snap.CPU, Tone: "lilac"},
				{Label: "Uptime", Value: snap.Uptime, Tone: "lilac"},
				{Label: "Load", Value: snap.LoadAvg, Tone: "lilac"},
				{Label: "Memory", Value: fmt.Sprintf("%d MiB / %d MiB (%d%% via %s)", snap.MemUsedMB, snap.MemTotalMB, snap.MemPercent, snap.MemSource), Tone: "amber"},
			},
		}

	case "whoami":
		return components.CLIResult{
			Heading: "Fitznigel Diamond Daniel Ginting (@ngxid18)",
			Summary: "System Administrator & Infrastructure Engineer focused on Linux/Windows administration, Btrfs CoW storage, rootless containers, and segmented network security.",
			Links: []components.CLILink{
				{Label: "GitHub Profile", URL: h.cfg.GitHubURL, External: true},
			},
		}

	case "uname", "uname -a":
		snap := h.telemetry.Snapshot()
		return components.CLIResult{
			Summary: fmt.Sprintf("Linux %s %s %s GNU/Linux", snap.Host, snap.Kernel, snap.Architecture),
		}

	case "uptime":
		snap := h.telemetry.Snapshot()
		return components.CLIResult{
			Lines: []components.CLILine{
				{Label: "Uptime", Value: snap.Uptime, Tone: "amber"},
				{Label: "Load Avg (1m, 5m, 15m)", Value: snap.LoadAvg, Tone: "lilac"},
			},
		}

	case "projects":
		projects, err := h.projects.ListProjects(r.Context())
		if err != nil {
			return components.CLIResult{Summary: "Failed to load projects.", IsError: true}
		}
		lines := make([]components.CLILine, 0, len(projects))
		links := make([]components.CLILink, 0, len(projects))
		for _, p := range projects {
			lines = append(lines, components.CLILine{Label: p.Title, Value: p.Tagline, Tone: "amber"})
			links = append(links, components.CLILink{Label: "/projects/" + p.Slug, URL: "/projects/" + p.Slug})
		}
		return components.CLIResult{Heading: "Featured Projects", Lines: lines, Links: links}

	case "writeups":
		writeups, err := h.writeups.ListWriteups(r.Context())
		if err != nil {
			return components.CLIResult{Summary: "Failed to load write-ups.", IsError: true}
		}
		lines := make([]components.CLILine, 0, len(writeups))
		links := make([]components.CLILink, 0, len(writeups))
		for _, w := range writeups {
			lines = append(lines, components.CLILine{Label: w.Category, Value: w.Title, Tone: "lilac"})
			links = append(links, components.CLILink{Label: "/writeups/" + w.Slug, URL: "/writeups/" + w.Slug})
		}
		return components.CLIResult{Heading: "Infrastructure Write-ups", Lines: lines, Links: links}

	case "skills":
		return components.CLIResult{
			Heading: "Core Technical Stack",
			Lines: []components.CLILine{
				{Label: "OS & Virtualization", Value: "Arch, Debian, RHEL, Windows Server, Hyper-V, Proxmox VE, LXC/Podman", Tone: "amber"},
				{Label: "Storage", Value: "Btrfs CoW subvolumes, Snapper rollbacks, RAID 0/1/10, zstd", Tone: "lilac"},
				{Label: "Networking & Security", Value: "VLAN segmentation, Linux Bridge, nftables, Caddy/Nginx, TLS", Tone: "lilac"},
				{Label: "Backend & Web", Value: "Go 1.24+, templ, HTMX, TypeScript, Tailwind CSS v4, PostgreSQL 18", Tone: "amber"},
			},
		}

	case "contact":
		links := []components.CLILink{
			{Label: "GitHub", URL: h.cfg.GitHubURL, External: true},
			{Label: "Email: " + h.cfg.ContactEmail, URL: "mailto:" + h.cfg.ContactEmail},
		}
		if h.cvURL != "" {
			links = append(links, components.CLILink{Label: "Download CV (PDF)", URL: h.cvURL, External: strings.HasPrefix(h.cvURL, "http")})
		}
		return components.CLIResult{
			Heading: "Contact Channels",
			Summary: "Available for infrastructure engineering, Linux systems, and container architecture inquiries.",
			Links:   links,
		}

	case "clear":
		return components.CLIResult{
			Summary: "Terminal buffer cleared. Type 'help' to list commands.",
		}

	default:
		return components.CLIResult{
			Summary: fmt.Sprintf("sh: %s: command not found. Type 'help' for supported commands.", cmd),
			IsError: true,
		}
	}
}
