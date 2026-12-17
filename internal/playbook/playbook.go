// Package playbook embeds the engineering playbook library — 16 volumes of
// architecture, data, platform, integration, application, DevSecOps,
// documentation, vendor, AI, delivery, GIS, stakeholder, PCI and
// process-automation standards plus the mandated artefact template pack —
// and serves retrieval (catalog, list, search, read, section, template) to
// agent sessions.
//
// The content/ tree is a vendored snapshot of the agent-framework playbook
// (snapshot 2026-12-15). Re-vendor by replacing content/ with a fresh copy
// of the library; manifest.json and INDEX.md inside it are the upstream
// generated snapshots. The manifest drives grouping and titles; section
// lists are parsed from the files themselves (the upstream manifest's
// sections array is unreliable).
package playbook

import (
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"path"
	"regexp"
	"sort"
	"strings"
	"sync"
)

//go:embed all:content
var contentFS embed.FS

const (
	contentPrefix = "content/"
	metaGroup     = "Meta"

	// ReadLimit is the default cap for Read/Section/Template output.
	ReadLimit = 48 * 1024
	// SearchExcerptLen caps one search-match excerpt.
	searchExcerptLen = 240
	// maxSearchPerFile spreads search results across files.
	maxSearchPerFile = 3
)

// File is one playbook document.
type File struct {
	Path     string   `json:"path"` // library-relative, e.g. "Templates/ADR-Template.md"
	Title    string   `json:"title"`
	Group    string   `json:"group"`
	Size     int      `json:"size"`     // bytes
	Sections []string `json:"sections"` // heading texts, e.g. "1.0 Introduction"
}

// Group is one library section: a volume, the umbrella playbook, or
// Templates/Meta.
type Group struct {
	Name  string  `json:"name"`
	Files []*File `json:"files"`
}

// Match is one Search hit: the file, the section the hit sits in, and a
// short verbatim excerpt of the matching line.
type Match struct {
	Path    string `json:"path"`
	Title   string `json:"title"`
	Group   string `json:"group"`
	Section string `json:"section"`
	Line    int    `json:"line"` // 1-based
	Excerpt string `json:"excerpt"`
}

type heading struct {
	line  int // 0-based index into the file's lines
	level int
	num   string // "1.2" when the heading is numbered, else ""
	text  string // full heading text without the # marks
}

type parsedFile struct {
	meta     *File
	body     string
	lines    []string
	headings []heading
}

// Library is the loaded playbook: the immutable retrieval surface.
type Library struct {
	name    string
	version string
	groups  []Group
	byPath  map[string]*parsedFile
	byLower map[string]*parsedFile
	order   []*parsedFile // deterministic iteration order
}

var defaultLib = sync.OnceValues(Load)

// Default returns the process-wide library, loading it once.
func Default() (*Library, error) { return defaultLib() }

// Name reports the library's display name and version.
func (l *Library) Name() string {
	if l.version == "" {
		return l.name
	}
	return fmt.Sprintf("%s v%s", l.name, l.version)
}

type manifestFile struct {
	Path  string `json:"path"`
	Title string `json:"title"`
}

type manifestGroup struct {
	Name  string         `json:"name"`
	Files []manifestFile `json:"files"`
}

type manifest struct {
	Name    string          `json:"name"`
	Version string          `json:"version"`
	Groups  []manifestGroup `json:"groups"`
}

// Load reads the embedded content and builds the retrieval index. It fails
// loudly when manifest.json lists a file that is not in the tree (vendoring
// drift), but tolerates content files the manifest does not know about:
// they are attached to their top-level directory's group (or Meta at the
// root) so retrieval never silently loses content.
func Load() (*Library, error) {
	mb, err := contentFS.ReadFile(contentPrefix + "manifest.json")
	if err != nil {
		return nil, fmt.Errorf("playbook: read manifest: %w", err)
	}
	var mf manifest
	if err := json.Unmarshal(mb, &mf); err != nil {
		return nil, fmt.Errorf("playbook: parse manifest: %w", err)
	}

	l := &Library{
		name:    mf.Name,
		version: mf.Version,
		byPath:  map[string]*parsedFile{},
		byLower: map[string]*parsedFile{},
	}

	// Walk the tree once: every markdown/JSON file becomes a parsedFile.
	walkErr := fs.WalkDir(contentFS, "content", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || p == "content/manifest.json" {
			return err
		}
		body, err := contentFS.ReadFile(p)
		if err != nil {
			return err
		}
		rel := strings.TrimPrefix(p, contentPrefix)
		l.register(rel, string(body))
		return nil
	})
	if walkErr != nil {
		return nil, fmt.Errorf("playbook: walk content: %w", walkErr)
	}

	// Manifest order defines group order; manifest titles override parsed ones.
	known := map[string]bool{}
	for _, g := range mf.Groups {
		l.groups = append(l.groups, Group{Name: g.Name})
		for _, f := range g.Files {
			known[f.Path] = true
			pf := l.byPath[f.Path]
			if pf == nil {
				return nil, fmt.Errorf("playbook: manifest lists %q but the file is missing from content/", f.Path)
			}
			if f.Title != "" {
				pf.meta.Title = f.Title
			}
			pf.meta.Group = g.Name
			l.groupFor(g.Name).Files = append(l.groupFor(g.Name).Files, pf.meta)
		}
	}
	// Unmanifested files (upstream drift): keep them, grouped by top-level.
	for _, pf := range l.order {
		if known[pf.meta.Path] {
			continue
		}
		g := metaGroup
		if top := strings.SplitN(pf.meta.Path, "/", 2)[0]; top != "README.md" && top != "INDEX.md" {
			g = top
		}
		pf.meta.Group = g
		l.groupFor(g).Files = append(l.groupFor(g).Files, pf.meta)
	}

	sort.SliceStable(l.groups, func(i, j int) bool { return groupRank(l.groups[i].Name) < groupRank(l.groups[j].Name) })
	return l, nil
}

// register parses one file and adds it to the indexes (no group assignment).
func (l *Library) register(relPath, body string) {
	if l.byPath[relPath] != nil {
		return
	}
	pf := parseFile(relPath, body)
	pf.meta.Size = len(body)
	l.byPath[relPath] = pf
	l.byLower[strings.ToLower(relPath)] = pf
	l.order = append(l.order, pf)
}

// groupFor returns the group with the given name, appending it when new.
func (l *Library) groupFor(name string) *Group {
	for i := range l.groups {
		if l.groups[i].Name == name {
			return &l.groups[i]
		}
	}
	l.groups = append(l.groups, Group{Name: name})
	return &l.groups[len(l.groups)-1]
}

// groupRank sorts Templates and Meta first, then the umbrella playbook,
// then volumes numerically, then anything else alphabetically.
func groupRank(name string) int {
	switch {
	case name == "Templates":
		return 0
	case name == metaGroup:
		return 1
	case name == "Engineering Playbook":
		return 2
	case strings.HasPrefix(name, "Volume "):
		return 3
	default:
		return 4
	}
}

var (
	headingRe    = regexp.MustCompile(`^(#{1,6})\s+(.+?)\s*#*\s*$`)
	sectionNumRe = regexp.MustCompile(`^(\d+(?:\.\d+)*)\.?\s+(.+)$`)
)

// parseFile splits a document into lines and headings (skipping fenced code
// blocks so "#" lines inside them are not headings).
func parseFile(relPath, body string) *parsedFile {
	lines := strings.Split(strings.ReplaceAll(body, "\r\n", "\n"), "\n")
	pf := &parsedFile{body: body, lines: lines}
	fence := false
	firstH1 := ""
	for i, ln := range lines {
		trimmed := strings.TrimSpace(ln)
		if strings.HasPrefix(trimmed, "```") || strings.HasPrefix(trimmed, "~~~") {
			fence = !fence
			continue
		}
		if fence {
			continue
		}
		m := headingRe.FindStringSubmatch(ln)
		if m == nil {
			continue
		}
		h := heading{line: i, level: len(m[1]), text: strings.TrimSpace(m[2])}
		if sm := sectionNumRe.FindStringSubmatch(h.text); sm != nil {
			h.num = sm[1]
		}
		pf.headings = append(pf.headings, h)
		if h.level == 1 && firstH1 == "" {
			firstH1 = h.text
		}
	}
	sections := make([]string, 0, len(pf.headings))
	for _, h := range pf.headings {
		sections = append(sections, h.text)
	}
	title := firstH1
	if title == "" {
		title = strings.TrimSuffix(path.Base(relPath), ".md")
	}
	pf.meta = &File{Path: relPath, Title: title, Sections: sections}
	return pf
}

// Catalog renders the library map for prompts and the playbook tool's
// catalog action: groups and file titles (basenames keep it scannable;
// list/search return full paths).
func (l *Library) Catalog() string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s — %d files, %d groups.\n", l.Name(), len(l.order), len(l.groups))
	b.WriteString("Actions: list(group), search(query), read(path), section(path, number), template(name).\n")
	b.WriteString("Cite standards as \"Volume N §X — Title\". Placeholders like [SET] are deployment-specific: never invent them.\n")
	for _, g := range l.groups {
		if len(g.Files) == 0 {
			continue
		}
		fmt.Fprintf(&b, "\n== %s (%d files)\n", g.Name, len(g.Files))
		for _, f := range g.Files {
			fmt.Fprintf(&b, "  %s — %s\n", path.Base(f.Path), f.Title)
		}
	}
	return b.String()
}

// ListGroup returns the groups whose names match (case-insensitive
// substring; empty matches all), with each file's full path and sections.
func (l *Library) ListGroup(name string) []Group {
	var out []Group
	for _, g := range l.groups {
		if name == "" || strings.Contains(strings.ToLower(g.Name), strings.ToLower(name)) {
			out = append(out, g)
		}
	}
	return out
}

// Search finds case-insensitive substring hits across the whole library.
// Results are capped (limit, default 20, max 50) and spread across files
// (max 3 hits per file) so one chatty document cannot crowd out the rest.
func (l *Library) Search(query string, limit int) []Match {
	query = strings.TrimSpace(query)
	if query == "" {
		return nil
	}
	if limit <= 0 || limit > 50 {
		limit = 20
	}
	q := strings.ToLower(query)
	var out []Match
	perFile := map[string]int{}
	for _, pf := range l.order {
		if perFile[pf.meta.Path] >= maxSearchPerFile {
			continue
		}
		for i, ln := range pf.lines {
			if !strings.Contains(strings.ToLower(ln), q) {
				continue
			}
			perFile[pf.meta.Path]++
			out = append(out, Match{
				Path:    pf.meta.Path,
				Title:   pf.meta.Title,
				Group:   pf.meta.Group,
				Section: pf.sectionAt(i),
				Line:    i + 1,
				Excerpt: clampLine(strings.TrimSpace(ln), searchExcerptLen),
			})
			if len(out) >= limit {
				return out
			}
			if perFile[pf.meta.Path] >= maxSearchPerFile {
				break
			}
		}
	}
	return out
}

// sectionAt returns the "num text" of the last heading at or before line i.
func (pf *parsedFile) sectionAt(i int) string {
	sec := ""
	for _, h := range pf.headings {
		if h.line > i {
			break
		}
		sec = h.text
	}
	return sec
}

// Read returns a whole file, capped at max bytes (0 = ReadLimit). Truncation
// is marked so the caller knows the text is partial.
func (l *Library) Read(p string, max int) (string, error) {
	pf, err := l.resolve(p)
	if err != nil {
		return "", err
	}
	return clampText(pf.body, max), nil
}

// Section extracts one numbered section ("1.2", "§1.2", "6.6", or a heading
// substring) from a file: from its heading to the next heading of the same
// or higher level. Falls back exact-number → number-prefix → heading-text
// substring.
func (l *Library) Section(p, number string) (string, error) {
	pf, err := l.resolve(p)
	if err != nil {
		return "", err
	}
	q := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(number), "§"))
	q = strings.TrimSuffix(q, ".")
	if q == "" {
		return "", fmt.Errorf("section: number is required (e.g. \"1.2\")")
	}
	var match *heading
	var prefixHits []*heading
	for i := range pf.headings {
		h := &pf.headings[i]
		switch {
		case h.num == q && match == nil:
			match = h
		case h.num != "" && strings.HasPrefix(h.num, q+"."):
			prefixHits = append(prefixHits, h)
		}
	}
	if match == nil && len(prefixHits) > 0 {
		match = prefixHits[0]
	}
	if match == nil {
		for i := range pf.headings {
			h := &pf.headings[i]
			if strings.Contains(strings.ToLower(h.text), strings.ToLower(q)) {
				match = h
				break
			}
		}
	}
	if match == nil {
		return "", fmt.Errorf("section %q not found in %s (available: %s)", number, pf.meta.Path, l.sectionList(pf))
	}
	end := len(pf.lines)
	for _, h := range pf.headings {
		if h.line > match.line && h.level <= match.level {
			end = h.line
			break
		}
	}
	return clampText(strings.Join(pf.lines[match.line:end], "\n"), ReadLimit), nil
}

// sectionList renders up to 20 heading numbers/titles for error hints.
func (l *Library) sectionList(pf *parsedFile) string {
	var nums []string
	for _, h := range pf.headings {
		if h.num != "" {
			nums = append(nums, h.num)
		}
		if len(nums) >= 20 {
			break
		}
	}
	if len(nums) == 0 {
		return "no numbered sections"
	}
	return strings.Join(nums, ", ")
}

// Templates returns the mandated artefact templates.
func (l *Library) Templates() []Group { return l.ListGroup("Templates") }

// Template returns one template by path, basename, or unique substring of
// the basename (case-insensitive), capped at ReadLimit.
func (l *Library) Template(name string) (string, error) {
	pf, err := l.resolveTemplate(name)
	if err != nil {
		return "", err
	}
	return clampText(pf.body, ReadLimit), nil
}

// resolveTemplate matches only within the Templates group.
func (l *Library) resolveTemplate(name string) (*parsedFile, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, fmt.Errorf("template: name is required (see action=list group=Templates)")
	}
	for _, g := range l.groups {
		if g.Name != "Templates" {
			continue
		}
		for _, f := range g.Files {
			if f.Path == name {
				return l.byPath[name], nil
			}
		}
	}
	pf, err := l.resolveIn(name, l.groupFiles("Templates"))
	if err != nil {
		var names []string
		for _, f := range l.groupFiles("Templates") {
			names = append(names, path.Base(f.meta.Path))
		}
		return nil, fmt.Errorf("template %q not found; templates: %s", name, strings.Join(names, ", "))
	}
	return pf, nil
}

// resolve maps a user-supplied path (full, basename, or unique substring of
// a basename; backslashes and ./ accepted) to a file. The whitelist is the
// loaded tree, so traversal outside it is impossible.
func (l *Library) resolve(p string) (*parsedFile, error) {
	p = strings.TrimSpace(strings.ReplaceAll(p, "\\", "/"))
	p = strings.TrimPrefix(strings.TrimPrefix(p, "./"), contentPrefix)
	if pf, ok := l.byPath[p]; ok {
		return pf, nil
	}
	if exact, ok := l.byLower[strings.ToLower(p)]; ok {
		return exact, nil
	}
	return l.resolveIn(p, l.order)
}

// resolveIn matches within a candidate set: unique basename (case-
// insensitive), then unique basename substring. Ambiguity lists candidates.
func (l *Library) resolveIn(p string, candidates []*parsedFile) (*parsedFile, error) {
	base := path.Base(p)
	var exactHits, subHits []*parsedFile
	for _, pf := range candidates {
		b := path.Base(pf.meta.Path)
		switch {
		case strings.EqualFold(b, base):
			exactHits = append(exactHits, pf)
		case strings.Contains(strings.ToLower(b), strings.ToLower(base)):
			subHits = append(subHits, pf)
		}
	}
	if len(exactHits) == 1 {
		return exactHits[0], nil
	}
	hits := exactHits
	if len(hits) == 0 {
		hits = subHits
	}
	if len(hits) == 1 {
		return hits[0], nil
	}
	if len(hits) > 1 {
		var names []string
		for _, pf := range hits {
			if len(names) >= 10 {
				names = append(names, "…")
				break
			}
			names = append(names, pf.meta.Path)
		}
		return nil, fmt.Errorf("ambiguous path %q, candidates: %s", p, strings.Join(names, ", "))
	}
	return nil, fmt.Errorf("not found: %q (use action=catalog/list/search to find paths)", p)
}

func (l *Library) groupFiles(name string) []*parsedFile {
	var out []*parsedFile
	for _, pf := range l.order {
		if pf.meta.Group == name {
			out = append(out, pf)
		}
	}
	return out
}

// clampText truncates to max bytes (0 = ReadLimit) with an explicit marker.
func clampText(s string, max int) string {
	if max <= 0 {
		max = ReadLimit
	}
	if len(s) <= max {
		return s
	}
	return s[:max] + fmt.Sprintf("\n\n[... truncated at %d KiB — use section(path, number) for a slice]", max/1024)
}

// clampLine truncates one line for search excerpts.
func clampLine(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max] + "…"
}
