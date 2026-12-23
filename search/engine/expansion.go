// Package engine provides a high-performance fuzzy search engine for Appman catalog entries.
package engine

import (
	"slices"
	"strings"
)

// QueryExpander handles query expansion with synonyms, aliases, and abbreviations.
type QueryExpander struct {
	synonyms        map[string][]string
	abbreviations   map[string]string
	categoryAliases map[string][]string
}

// NewQueryExpander creates a new query expander with built-in tech synonyms.
func NewQueryExpander() *QueryExpander {
	qe := &QueryExpander{
		synonyms:        make(map[string][]string),
		abbreviations:   make(map[string]string),
		categoryAliases: make(map[string][]string),
	}
	qe.loadBuiltinExpansions()
	return qe
}

// loadBuiltinExpansions loads common tech synonyms and abbreviations.
func (qe *QueryExpander) loadBuiltinExpansions() {
	// Common abbreviations
	qe.abbreviations = map[string]string{
		"vscode":        "visual studio code",
		"vs code":       "visual studio code",
		"k8s":           "kubernetes",
		"kube":          "kubernetes",
		"tf":            "terraform",
		"gh":            "github",
		"gh cli":        "github cli",
		"aws":           "amazon web services",
		"gcp":           "google cloud platform",
		"az":            "azure",
		"ci":            "continuous integration",
		"cd":            "continuous deployment",
		"cicd":          "continuous integration deployment",
		"db":            "database",
		"sql":           "database",
		"nosql":         "database",
		"kv":            "key value",
		"api":           "application programming interface",
		"rest":          "api",
		"graphql":       "api",
		"grpc":          "api",
		"ui":            "user interface",
		"ux":            "user experience",
		"cli":           "command line interface",
		"tui":           "terminal user interface",
		"gui":           "graphical user interface",
		"ide":           "integrated development environment",
		"editor":        "code editor",
		"vim":           "editor",
		"nvim":          "neovim editor",
		"emacs":         "editor",
		"docker":        "container",
		"container":     "container",
		"podman":        "container",
		"helm":          "kubernetes package manager",
		"kubectl":       "kubernetes",
		"k9s":           "kubernetes",
		"lens":          "kubernetes",
		"rancher":       "kubernetes",
		"argocd":        "kubernetes",
		"flux":          "kubernetes",
		"prometheus":    "monitoring",
		"grafana":       "monitoring",
		"loki":          "logging",
		"jaeger":        "tracing",
		"zipkin":        "tracing",
		"otel":          "opentelemetry",
		"opentelemetry": "observability",
		"redis":         "cache database",
		"postgres":      "postgresql database",
		"pg":            "postgresql database",
		"mysql":         "database",
		"mariadb":       "database",
		"mongodb":       "database",
		"mongo":         "database",
		"elasticsearch": "search",
		"elastic":       "search",
		"kafka":         "messaging",
		"rabbitmq":      "messaging",
		"nats":          "messaging",
		"etcd":          "key value",
		"consul":        "service mesh",
		"vault":         "secrets",
		"ansible":       "automation",
		"terraform":     "infrastructure as code",
		"packer":        "infrastructure",
		"vagrant":       "virtualization",
		"virtualbox":    "virtualization",
		"vmware":        "virtualization",
		"qemu":          "virtualization",
		"libvirt":       "virtualization",
		"wireshark":     "network analysis",
		"tcpdump":       "network",
		"curl":          "http client",
		"httpie":        "http client",
		"postman":       "api client",
		"insomnia":      "api client",
		"dbeaver":       "database client",
		"tableplus":     "database client",
		"datagrip":      "database client",
		"redis insight": "redis client",
		"medis":         "redis client",
		"another redis": "redis client",
	}

	// Synonyms (bidirectional)
	qe.synonyms = map[string][]string{
		"editor":         {"code editor", "text editor", "ide", "vim", "neovim", "emacs", "vscode", "vs code"},
		"terminal":       {"shell", "console", "cli", "command line", "bash", "zsh", "fish"},
		"container":      {"docker", "podman", "containerization"},
		"kubernetes":     {"k8s", "kube", "kubernetes cluster", "container orchestration"},
		"database":       {"db", "sql", "nosql", "datastore"},
		"cache":          {"redis", "memcached", "key value store", "kv store"},
		"monitoring":     {"observability", "metrics", "prometheus", "grafana", "datadog"},
		"logging":        {"logs", "log aggregation", "loki", "elk", "efk"},
		"tracing":        {"distributed tracing", "jaeger", "zipkin", "opentelemetry"},
		"api":            {"rest", "graphql", "grpc", "web api", "http api"},
		"github":         {"gh", "git hub", "source control", "version control"},
		"git":            {"version control", "source control", "github", "gitlab", "bitbucket"},
		"ci/cd":          {"continuous integration", "continuous deployment", "pipeline", "github actions", "gitlab ci", "jenkins"},
		"infrastructure": {"iac", "terraform", "pulumi", "cloudformation", "ansible"},
		"virtualization": {"vm", "virtual machine", "virtualbox", "vmware", "qemu", "libvirt"},
		"network":        {"networking", "vpn", "proxy", "load balancer", "firewall"},
		"security":       {"sec", "vulnerability", "scan", "audit", "compliance"},
		"backup":         {"restore", "disaster recovery", "snapshots"},
		"file manager":   {"file explorer", "ranger", "lf", "nnn", "thunar", "nautilus"},
		"browser":        {"web browser", "firefox", "chrome", "chromium", "brave", "edge", "safari"},
		"email":          {"mail", "mail client", "thunderbird", "evolution", "k9"},
		"chat":           {"messaging", "slack", "discord", "matrix", "element", "irc", "telegram"},
		"video":          {"video conferencing", "zoom", "teams", "meet", "jitsi"},
		"password":       {"password manager", "bitwarden", "1password", "keepass", "lastpass", "vault"},
		"notes":          {"note taking", "obsidian", "notion", "joplin", "logseq", "roam"},
		"markdown":       {"md", "markdown editor", "typora", "marktext", "obsidian"},
		"pdf":            {"pdf reader", "pdf editor", "zathura", "okular", "evince", "master pdf"},
		"image":          {"image viewer", "image editor", "gimp", "krita", "inkscape", "darktable"},
		"audio":          {"audio editor", "audacity", "ardour", "lmms", "reaper"},
		"video editor":   {"video editing", "kdenlive", "davinci", "blender", "shotcut", "openshot"},
		"download":       {"downloader", "aria2", "wget", "curl", "motrix", "fdm"},
		"archive":        {"compression", "zip", "tar", "gzip", "7zip", "rar", "peazip"},
		"sync":           {"synchronization", "syncthing", "rsync", "rclone", "dropbox", "nextcloud"},
		"vpn":            {"virtual private network", "wireguard", "openvpn", "tailscale", "zerotier"},
		"proxy":          {"reverse proxy", "nginx", "traefik", "caddy", "haproxy", "envoy"},
		"load balancer":  {"lb", "haproxy", "nginx", "traefik", "envoy"},
		"firewall":       {"ufw", "iptables", "nftables", "firewalld", "crowdsec"},
		"dns":            {"domain name system", "bind", "unbound", "pihole", "adguard"},
		"ssh":            {"secure shell", "openssh", "putty", "mosh", "eternal terminal"},
		"remote desktop": {"rdp", "vnc", "spice", "teamviewer", "anydesk", "rustdesk"},
		"file transfer":  {"scp", "sftp", "rsync", "filezilla", "winscp", "cyberduck"},
	}

	// Category aliases for better filtering
	qe.categoryAliases = map[string][]string{
		"utility":     {"tools", "utilities", "cli tools", "command line tools"},
		"network":     {"networking", "net", "internet", "connectivity"},
		"development": {"dev", "programming", "coding", "software development"},
		"database":    {"db", "databases", "data store", "datastore"},
		"monitoring":  {"observability", "metrics", "telemetry"},
		"security":    {"sec", "infosec", "cybersecurity"},
		"editor":      {"code editor", "text editor", "ide"},
		"terminal":    {"shell", "console", "cli"},
		"container":   {"docker", "containerization", "containers"},
		"cloud":       {"cloud computing", "aws", "gcp", "azure"},
	}
}

// Expand expands a query with synonyms and abbreviations.
// Returns the original query plus expanded terms.
func (qe *QueryExpander) Expand(query string) []string {
	if query == "" {
		return nil
	}

	q := strings.ToLower(strings.TrimSpace(query))
	expanded := []string{q}

	// Check abbreviations first
	if expandedTerm, ok := qe.abbreviations[q]; ok {
		expanded = append(expanded, expandedTerm)
		// Also add synonyms of the expanded term
		if syns, ok := qe.synonyms[expandedTerm]; ok {
			expanded = append(expanded, syns...)
		}
	}

	// Check direct synonyms
	if syns, ok := qe.synonyms[q]; ok {
		expanded = append(expanded, syns...)
	}

	// Check partial matches in synonyms (e.g., "code" in "code editor")
	for term, syns := range qe.synonyms {
		if strings.Contains(q, term) || strings.Contains(term, q) {
			expanded = append(expanded, syns...)
		}
	}

	// Deduplicate
	seen := make(map[string]struct{})
	result := make([]string, 0, len(expanded))
	for _, t := range expanded {
		t = strings.TrimSpace(t)
		if t == "" {
			continue
		}
		if _, ok := seen[t]; !ok {
			seen[t] = struct{}{}
			result = append(result, t)
		}
	}

	return result
}

// Aliases returns other names for exactly this query, best first:
// "k8s" gives "kubernetes". Unlike Expand it adds no loosely related terms.
func (qe *QueryExpander) Aliases(query string) []string {
	q := strings.ToLower(strings.TrimSpace(query))
	var out []string
	if full, ok := qe.abbreviations[q]; ok && full != q {
		out = append(out, full)
	}
	var terms []string
	for term, synonyms := range qe.synonyms {
		if term != q && slices.Contains(synonyms, q) {
			terms = append(terms, term)
		}
	}
	slices.Sort(terms) // map order is random
	return append(append(out, terms...), qe.synonyms[q]...)
}

// ExpandCategory expands a category filter with aliases.
func (qe *QueryExpander) ExpandCategory(category string) []string {
	cat := strings.ToLower(strings.TrimSpace(category))
	result := []string{cat}

	if aliases, ok := qe.categoryAliases[cat]; ok {
		result = append(result, aliases...)
	}

	// Also check reverse mapping
	for k, aliases := range qe.categoryAliases {
		for _, a := range aliases {
			if a == cat {
				result = append(result, k)
				result = append(result, aliases...)
			}
		}
	}

	// Deduplicate
	seen := make(map[string]struct{})
	unique := make([]string, 0, len(result))
	for _, c := range result {
		c = strings.TrimSpace(c)
		if c == "" {
			continue
		}
		if _, ok := seen[c]; !ok {
			seen[c] = struct{}{}
			unique = append(unique, c)
		}
	}

	return unique
}

// AddCustomSynonym adds a custom synonym mapping.
func (qe *QueryExpander) AddCustomSynonym(term string, synonyms []string) {
	qe.synonyms[strings.ToLower(term)] = synonyms
}

// AddCustomAbbreviation adds a custom abbreviation expansion.
func (qe *QueryExpander) AddCustomAbbreviation(abbrev, expansion string) {
	qe.abbreviations[strings.ToLower(abbrev)] = strings.ToLower(expansion)
}
