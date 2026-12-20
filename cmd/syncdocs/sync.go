package main

import (
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"
)

// Languages of the site. English is read from <name>.md, Chinese from <name>.zh-CN.md, and each is
// written to the folder of its language.
const (
	english = "en-US"
	chinese = "zh-CN"
)

// Target is one repository whose docs the site serves: where its pages are written and where
// they are shown.
type Target struct {
	Repo string // the GitHub path, such as liustack/tifa
	Base string // the address of the docs area, such as /docs
	Out  string // the folder of the collection, such as content/docs
}

// siteURLs is the address of every doc of the site by its repository and its path in it, for both
// languages: liustack/tifa/docs/start/app.md and liustack/tifa/docs/start/app.zh-CN.md are both
// /docs/start/app. Every target adds its docs, so a link may cross from one repository to another.
var siteURLs = map[string]string{}

// titleSlugs is the anchor of the title of each doc, by the same key.
var titleSlugs = map[string]string{}

var nonSlug = regexp.MustCompile(`[^\p{L}\p{N}_ -]`)

// slugify is the id Tifa gives a heading: the text in lower case without punctuation, and - for spaces.
func slugify(text string) string {
	return strings.ReplaceAll(nonSlug.ReplaceAllString(strings.ToLower(text), ""), " ", "-")
}

// section is a folder of docs/ for apps: one group of the sidebar.
type section struct {
	slug           string
	order          int
	title, zhTitle string
}

// source is one doc in both languages.
type source struct {
	base           string
	section        *section
	name           string // file name without .md
	order          int
	enSrc, zhSrc   string // paths in the Tifa repository
	en, zh         frontMatter
	enBody, zhBody []byte
	first          bool // the first doc of the sidebar, which is at the address of the docs itself
}

// url is the address of the doc on the site. The first doc is at the address of the docs, as
// /docs, and its own path sends there.
func (s source) url() string {
	if s.first {
		return s.base
	}
	return s.base + "/" + s.section.slug + "/" + s.name
}

// Plan is the docs of one repository, read and ready to write.
type Plan struct {
	target  Target
	dir     string
	version string
	srcs    []source
}

// Sync reads the docs of the module in dir and writes the pages into out/en-US and out/zh-CN,
// which it empties first. See Load and Plan.Write.
func Sync(t Target, dir, version string) (int, error) {
	p, err := Load(t, dir, version)
	if err != nil {
		return 0, err
	}
	return p.Write()
}

// Load reads the docs of the module in dir. A folder of docs/ is a section when its index.md says
// audience: app. Its title and order come from index.md (index.zh-CN.md for Chinese), and each
// other doc of the folder with audience: app is a page, in the place its order says. Every page
// must have its Chinese file beside it. version is the version that links to other files of the
// repository name. The addresses of the docs are known to every later Write, so that a doc may
// link to a doc of another repository.
func Load(t Target, dir, version string) (*Plan, error) {
	indexes, err := filepath.Glob(filepath.Join(dir, "docs", "*", "index.md"))
	if err != nil {
		return nil, err
	}
	slices.Sort(indexes)
	var sections []*section
	var srcs []source
	for _, index := range indexes {
		folder := filepath.Dir(index)
		sec, err := readSection(dir, folder)
		if err != nil {
			return nil, err
		}
		if sec == nil {
			continue
		}
		sections = append(sections, sec)
		files, err := filepath.Glob(filepath.Join(folder, "*.md"))
		if err != nil {
			return nil, err
		}
		slices.Sort(files)
		for _, f := range files {
			base := filepath.Base(f)
			if base == "index.md" || strings.HasSuffix(base, ".zh-CN.md") {
				continue
			}
			s, ok, err := readSource(dir, sec, f)
			if err != nil {
				return nil, err
			}
			if ok {
				s.base = t.Base
				srcs = append(srcs, s)
			}
		}
	}
	if len(srcs) == 0 {
		return nil, fmt.Errorf("no docs for apps under %s/docs: does the module zip lack them?", dir)
	}
	slices.SortStableFunc(sections, func(a, b *section) int { return a.order - b.order })
	for i := 1; i < len(sections); i++ {
		if sections[i].order == sections[i-1].order {
			return nil, fmt.Errorf("the sections %s and %s both have order %d", sections[i-1].slug, sections[i].slug, sections[i].order)
		}
	}
	first := 0
	for i, s := range srcs {
		f := srcs[first]
		if s.section.order < f.section.order || s.section == f.section && s.order < f.order {
			first = i
		}
	}
	srcs[first].first = true
	for _, s := range srcs {
		enKey, zhKey := t.Repo+"/"+s.enSrc, t.Repo+"/"+s.zhSrc
		siteURLs[enKey], siteURLs[zhKey] = s.url(), s.url()
		title, _, _, err := takeTitle(s.enBody)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", s.enSrc, err)
		}
		titleSlugs[enKey] = slugify(title)
		_, id, _, err := takeTitle(s.zhBody)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", s.zhSrc, err)
		}
		if id == "" {
			return nil, fmt.Errorf("%s: the title has no {#id}: it needs the id of the English title, %s", s.zhSrc, titleSlugs[enKey])
		}
		titleSlugs[zhKey] = id
	}
	return &Plan{target: t, dir: dir, version: version, srcs: srcs}, nil
}

// Write empties out/en-US and out/zh-CN and writes the pages into them. It returns the number of
// docs, one per URL.
func (p *Plan) Write() (int, error) {
	t, dir, version, out := p.target, p.dir, p.version, p.target.Out
	for _, language := range []string{english, chinese} {
		if err := os.RemoveAll(filepath.Join(out, language)); err != nil {
			return 0, err
		}
	}
	for _, s := range p.srcs {
		for _, language := range []string{english, chinese} {
			src, front, body, group := s.enSrc, s.en, s.enBody, s.section.title
			if language == chinese {
				src, front, body, group = s.zhSrc, s.zh, s.zhBody, s.section.zhTitle
			}
			title, _, body, err := takeTitle(body)
			if err != nil {
				return 0, fmt.Errorf("%s: %w", src, err)
			}
			page := Page{
				Title:       title,
				Description: front.Description,
				Source:      src,
				Group:       group,
				GroupOrder:  s.section.order,
				Order:       s.order,
			}
			text, err := page.render(rewriteLinks(body, path.Dir(src), dir, version, t.Repo))
			if err != nil {
				return 0, fmt.Errorf("%s: %w", src, err)
			}
			dst := filepath.Join(out, language, s.section.slug, s.name+".md")
			if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
				return 0, err
			}
			if err := os.WriteFile(dst, text, 0o644); err != nil {
				return 0, err
			}
		}
	}
	return len(p.srcs), nil
}

// readSection reads the index files of a folder. It returns nil for a folder that is not for apps.
func readSection(moduleDir, folder string) (*section, error) {
	en, _, err := readDoc(moduleDir, filepath.Join(folder, "index.md"))
	if err != nil {
		return nil, err
	}
	if en.Audience != "app" {
		return nil, nil
	}
	zhFile := filepath.Join(folder, "index.zh-CN.md")
	zh, _, err := readDoc(moduleDir, zhFile)
	if err != nil {
		return nil, err
	}
	rel := relPath(moduleDir, filepath.Join(folder, "index.md"))
	if en.Title == "" || zh.Title == "" || en.Order <= 0 {
		return nil, fmt.Errorf("%s and its Chinese file need a title, and %s an order above 0", rel, rel)
	}
	return &section{slug: filepath.Base(folder), order: en.Order, title: en.Title, zhTitle: zh.Title}, nil
}

// readSource reads a doc and its Chinese file. ok is false for a doc that is not for apps.
func readSource(moduleDir string, sec *section, file string) (source, bool, error) {
	en, enBody, err := readDoc(moduleDir, file)
	if err != nil {
		return source{}, false, err
	}
	switch en.Audience {
	case "app":
	case "":
		return source{}, false, fmt.Errorf("%s has no audience in its front matter: app or dev", relPath(moduleDir, file))
	default:
		return source{}, false, nil
	}
	enSrc := relPath(moduleDir, file)
	if en.Order <= 0 {
		return source{}, false, fmt.Errorf("%s has no order in its front matter: a doc for apps needs one above 0 for its place in the section", enSrc)
	}
	zhFile := strings.TrimSuffix(file, ".md") + ".zh-CN.md"
	zh, zhBody, err := readDoc(moduleDir, zhFile)
	if err != nil {
		return source{}, false, fmt.Errorf("%s has no Chinese file: %w", enSrc, err)
	}
	zhSrc := relPath(moduleDir, zhFile)
	for _, d := range []struct {
		src   string
		front frontMatter
	}{{enSrc, en}, {zhSrc, zh}} {
		if d.front.Description == "" {
			return source{}, false, fmt.Errorf("%s has no description in its front matter: a doc for apps needs one for its page", d.src)
		}
	}
	return source{
		section: sec, name: strings.TrimSuffix(filepath.Base(file), ".md"), order: en.Order,
		enSrc: enSrc, zhSrc: zhSrc, en: en, zh: zh, enBody: enBody, zhBody: zhBody,
	}, true, nil
}

func relPath(moduleDir, file string) string {
	rel, _ := filepath.Rel(moduleDir, file)
	return filepath.ToSlash(rel)
}

// readDoc reads a doc of the Tifa module: its front matter and its body.
func readDoc(moduleDir, file string) (frontMatter, []byte, error) {
	b, err := os.ReadFile(file)
	if err != nil {
		return frontMatter{}, nil, err
	}
	front, body, err := splitFront(b)
	if err != nil {
		return frontMatter{}, nil, fmt.Errorf("%s: %w", relPath(moduleDir, file), err)
	}
	return front, body, nil
}

// SyncChangelog writes the CHANGELOG.md of the module in dir as the page out/changelog.md, with
// its links rewritten as in the docs. Sync must have run first, for the places of the docs.
func SyncChangelog(dir, version, out string) error {
	b, err := os.ReadFile(filepath.Join(dir, "CHANGELOG.md"))
	if err != nil {
		return err
	}
	title, _, body, err := takeTitle(b)
	if err != nil {
		return fmt.Errorf("CHANGELOG.md: %w", err)
	}
	// The first paragraph says what the file is. Its first sentence is the description.
	intro, _, _ := strings.Cut(strings.TrimSpace(string(body)), "\n\n")
	desc, _, _ := strings.Cut(intro, ". ")
	page := Page{Title: title, Description: strings.TrimSuffix(desc, ".") + ".", Source: "CHANGELOG.md"}
	text, err := page.render(rewriteLinks(body, ".", dir, version, "liustack/tifa"))
	if err != nil {
		return err
	}
	if err := os.RemoveAll(out); err != nil {
		return err
	}
	if err := os.MkdirAll(out, 0o755); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(out, "changelog.md"), text, 0o644)
}

// frontMatter is what the docs of the Tifa repository say about themselves.
type frontMatter struct {
	Title       string `yaml:"title"` // of a section index
	Summary     string `yaml:"summary"`
	Description string `yaml:"description"`
	Audience    string `yaml:"audience"`
	Order       int    `yaml:"order"`
}

func splitFront(b []byte) (frontMatter, []byte, error) {
	var f frontMatter
	rest, ok := bytes.CutPrefix(b, []byte("---\n"))
	if !ok {
		return f, nil, fmt.Errorf("no front matter")
	}
	head, body, ok := bytes.Cut(rest, []byte("\n---\n"))
	if !ok {
		return f, nil, fmt.Errorf("front matter is not closed")
	}
	// Only title, summary, description, audience and order are read. read_when has items that are not valid YAML
	// (docs/dev.md has one that starts with a backtick), so its lines are left out, and the keys after it are kept.
	if err := yaml.Unmarshal(withoutReadWhen(head), &f); err != nil {
		return f, nil, fmt.Errorf("front matter: %w", err)
	}
	return f, body, nil
}

// withoutReadWhen is the front matter without the key read_when and its items.
func withoutReadWhen(head []byte) []byte {
	var out []byte
	in := false
	for _, line := range bytes.SplitAfter(head, []byte("\n")) {
		if bytes.HasPrefix(line, []byte("read_when:")) {
			in = true
			continue
		}
		if in && (bytes.HasPrefix(line, []byte(" ")) || bytes.HasPrefix(line, []byte("-")) || len(bytes.TrimSpace(line)) == 0) {
			continue
		}
		in = false
		out = append(out, line...)
	}
	return out
}

var titleID = regexp.MustCompile(`\s*\{#([^}\s]+)\}$`)

// takeTitle returns the text of the first "# " heading, the id a Chinese heading ends in as
// {#id} (empty when it has none, and not part of the text), and the body without that line: the
// page shows the title itself.
func takeTitle(body []byte) (title, id string, rest []byte, err error) {
	lines := strings.SplitAfter(string(body), "\n")
	fenced := false
	for i, l := range lines {
		if strings.HasPrefix(l, "```") || strings.HasPrefix(l, "~~~") {
			fenced = !fenced
		}
		if !fenced && strings.HasPrefix(l, "# ") {
			title := strings.TrimSpace(strings.ReplaceAll(l[2:], "`", ""))
			if m := titleID.FindStringSubmatch(title); m != nil {
				id = m[1]
				title = strings.TrimSpace(strings.TrimSuffix(title, m[0]))
			}
			return title, id, []byte(strings.Join(append(lines[:i:i], lines[i+1:]...), "")), nil
		}
	}
	return "", "", nil, fmt.Errorf("no # heading")
}

// Page is the front matter of a page of the site. It is the schema of the Doc type in content.go.
type Page struct {
	Title       string `yaml:"title"`
	Description string `yaml:"description"`
	Source      string `yaml:"source,omitempty"` // the file in the Tifa repository the page comes from
	Group       string `yaml:"group,omitempty"`
	GroupOrder  int    `yaml:"groupOrder,omitempty"`
	Order       int    `yaml:"order,omitempty"`
}

func (p Page) render(body []byte) ([]byte, error) {
	head, err := yaml.Marshal(p)
	if err != nil {
		return nil, err
	}
	return slices.Concat([]byte("---\n"), head, []byte("---\n"), body), nil
}

var linkTarget = regexp.MustCompile(`\]\(([^)\s]*)((?:\s+"[^"]*")?)\)`)

// rewriteLinks points the relative links of a doc at the site, or at the Tifa repository for
// everything that is not a page of the site. Code blocks and inline code stay as written.
func rewriteLinks(body []byte, srcDir, moduleDir, version, repo string) []byte {
	var out strings.Builder
	var fence string
	for _, line := range strings.SplitAfter(string(body), "\n") {
		t := strings.TrimLeft(line, " ")
		if fence != "" {
			if strings.HasPrefix(t, fence) {
				fence = ""
			}
			out.WriteString(line)
			continue
		}
		if m := fenceStart.FindString(t); m != "" {
			fence = m
			out.WriteString(line)
			continue
		}
		out.WriteString(mapOutsideCode(line, func(s string) string {
			return linkTarget.ReplaceAllStringFunc(s, func(m string) string {
				sub := linkTarget.FindStringSubmatch(m)
				return "](" + rewriteTarget(sub[1], srcDir, moduleDir, version, repo) + sub[2] + ")"
			})
		}))
	}
	return []byte(out.String())
}

var fenceStart = regexp.MustCompile("^(`{3,}|~{3,})")

// mapOutsideCode applies f to the parts of a line that are not inline code.
func mapOutsideCode(line string, f func(string) string) string {
	var out strings.Builder
	start := 0
	for i := 0; i < len(line); {
		if line[i] != '`' {
			i++
			continue
		}
		n := 0
		for i+n < len(line) && line[i+n] == '`' {
			n++
		}
		ticks := strings.Repeat("`", n)
		end := -1
		for j := i + n; j < len(line); {
			k := strings.Index(line[j:], ticks)
			if k < 0 {
				break
			}
			k += j
			run := 0
			for k+run < len(line) && line[k+run] == '`' {
				run++
			}
			if run == n {
				end = k + run
				break
			}
			j = k + run
		}
		if end < 0 {
			i += n
			continue
		}
		out.WriteString(f(line[start:i]))
		out.WriteString(line[i:end])
		start, i = end, end
	}
	out.WriteString(f(line[start:]))
	return out.String()
}

// githubDoc matches a link to a doc in the docs/ folder of one of our repositories on GitHub.
var githubDoc = regexp.MustCompile(`^https://github\.com/(liustack/[^/]+)/(?:blob|tree)/[^/]+/(docs/[^#]+\.md)(#.*)?$`)

// siteTarget is the page of the site for a doc of a repository, with the fragment kept unless it
// is the title of the page, which the page shows itself.
func siteTarget(key, frag string) (string, bool) {
	url, ok := siteURLs[key]
	if !ok {
		return "", false
	}
	if frag == "#"+titleSlugs[key] {
		frag = ""
	}
	return url + frag, true
}

// rewriteTarget maps one link target of a doc of repo. Absolute links, other schemes and anchors
// stay, except a link to a doc of one of our repositories on GitHub, which leads to its page.
func rewriteTarget(target, srcDir, moduleDir, version, repo string) string {
	if m := githubDoc.FindStringSubmatch(target); m != nil {
		if url, ok := siteTarget(m[1]+"/"+m[2], m[3]); ok {
			return url
		}
	}
	if target == "" || strings.HasPrefix(target, "#") || strings.HasPrefix(target, "/") || strings.Contains(strings.SplitN(target, "/", 2)[0], ":") {
		return target
	}
	file, frag, _ := strings.Cut(target, "#")
	if frag != "" {
		frag = "#" + frag
	}
	resolved := path.Join(srcDir, file)
	if url, ok := siteTarget(repo+"/"+resolved, frag); ok {
		return url
	}
	kind := "blob"
	if st, err := os.Stat(filepath.Join(moduleDir, filepath.FromSlash(resolved))); err == nil && st.IsDir() {
		kind = "tree"
	}
	return "https://github.com/" + repo + "/" + kind + "/" + gitRef(version) + "/" + resolved + frag
}

// gitRef is the tag of a release, or the commit of a pseudo-version such as
// v0.1.13-0.20261120205010-e5449dd316a7.
func gitRef(version string) string {
	if i := strings.LastIndexByte(version, '-'); i >= 0 && strings.Count(version, "-") >= 2 {
		return version[i+1:]
	}
	return version
}

// versionLink matches the part of a link to the Tifa repository that names a version.
var versionLink = regexp.MustCompile(`github\.com/liustack/tifa/(blob|tree)/[^/\s)"]+/`)

// PinLinks rewrites, in every file under the given folders, the version in links to the Tifa
// repository (github.com/liustack/tifa/blob/<ref>/ and .../tree/<ref>/) to the ref of version.
// Nothing else in a file changes. It returns the files it changed, in path order.
func PinLinks(roots []string, version string) ([]string, error) {
	ref := gitRef(version)
	var changed []string
	for _, root := range roots {
		err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return err
			}
			b, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			out := versionLink.ReplaceAllFunc(b, func(m []byte) []byte {
				kind := versionLink.FindSubmatch(m)[1]
				return []byte("github.com/liustack/tifa/" + string(kind) + "/" + ref + "/")
			})
			if bytes.Equal(out, b) {
				return nil
			}
			info, err := d.Info()
			if err != nil {
				return err
			}
			if err := os.WriteFile(p, out, info.Mode().Perm()); err != nil {
				return err
			}
			changed = append(changed, p)
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	return changed, nil
}
