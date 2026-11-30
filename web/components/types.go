package components

// PageMeta provides shared layout metadata, SEO context, and verified contact links.
type PageMeta struct {
	Title        string
	Description  string
	SiteURL      string
	ContactEmail string
	GitHubURL    string
	CVURL        string
	OSLabel      string
	Arch         string
	ActiveNav    string
}

// CLILine represents a single structured output line in the interactive CLI.
type CLILine struct {
	Label string
	Value string
	Tone  string // "amber", "lilac", "muted", "rose", or ""
}

// CLILink represents a safe external or internal link rendered by a CLI command.
type CLILink struct {
	Label    string
	URL      string
	External bool
}

// CLIResult is rendered strictly by templ auto-escaping (zero raw HTML strings).
type CLIResult struct {
	Heading string
	Summary string
	Lines   []CLILine
	Links   []CLILink
	IsError bool
}
