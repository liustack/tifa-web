// Command syncdocs writes the docs and the changelog of the Tifa version this site depends on
// into content/docs/en-US, content/docs/zh-CN and content/site, and the docs of the libraries
// pinned in libraries.go (liustack/sqlite and liustack/beastjs) into content/liustack-sqlite and
// content/beastjs, all the same way.
//
// The site has no copy of the docs and no list of them. Every run reads docs/ from the Tifa
// module in the Go module cache. Each folder there whose index.md says audience: app is a section
// of the sidebar, and each doc in it is a page, in English from <name>.md and in Chinese from the
// <name>.zh-CN.md that Tifa ships beside it. A page keeps its own front matter and its links, which
// point at pages of the site or at the Tifa repository. The folders of content/docs are generated
// and committed, so a build needs no step of its own, and CI checks they match. Run it with
// go generate, after pnpm install and whenever the Tifa version changes.
package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	tifaweb "github.com/liustack/tifa-web"
)

const modulePath = "github.com/liustack/tifa"

func main() {
	content, siteOut := "content", "content/site"
	if len(os.Args) > 1 {
		content = os.Args[1]
	}
	if len(os.Args) > 2 {
		siteOut = os.Args[2]
	}
	all, err := loadAll(content)
	if err != nil {
		log.Fatalf("syncdocs: %v", err)
	}
	if err := SyncChangelog(all.tifaDir, all.tifaVersion, siteOut); err != nil {
		log.Fatalf("syncdocs: %v", err)
	}
	fmt.Printf("syncdocs: the changelog of %s written to %s\n", all.tifaVersion, siteOut)
	for _, p := range all.plans {
		n, err := p.Write()
		if err != nil {
			log.Fatalf("syncdocs: %v", err)
		}
		fmt.Printf("syncdocs: %d docs of %s %s written to %s in %s and %s\n", n, p.target.Repo, p.version, p.target.Out, english, chinese)
	}
	// Links in the pages written by hand name the Tifa version of go.mod too.
	pinned, err := PinLinks([]string{"app/_locales", "content/pages"}, all.tifaVersion)
	if err != nil {
		log.Fatalf("syncdocs: %v", err)
	}
	for _, p := range pinned {
		fmt.Printf("syncdocs: links to Tifa now name %s: %s\n", gitRef(all.tifaVersion), p)
	}
}

// loaded is the docs of every area, read and not yet written.
type loaded struct {
	plans                []*Plan
	tifaDir, tifaVersion string
}

// loadAll reads the docs of Tifa, from go.mod, and of the libraries, from libraries.go, for
// collections below content. Every repository is read before any is written, so that a doc may
// link to a doc of another.
func loadAll(content string) (*loaded, error) {
	dir, version, err := tifaModule()
	if err != nil {
		return nil, err
	}
	all := &loaded{tifaDir: dir, tifaVersion: version}
	for _, a := range tifaweb.Areas {
		d, v, out := dir, version, filepath.Join(content, "docs")
		if a.Slug != tifaweb.TifaDocs.Slug {
			if v, err = a.Version(); err != nil {
				return nil, err
			}
			if d, err = moduleDir("github.com/"+a.Repo, v); err != nil {
				return nil, err
			}
			out = filepath.Join(content, a.Slug)
		}
		p, err := Load(Target{Repo: a.Repo, Base: a.Base, Out: out}, d, v)
		if err != nil {
			return nil, err
		}
		all.plans = append(all.plans, p)
	}
	return all, nil
}

// moduleDir downloads a module at a version into the module cache, with no change to go.mod, and
// returns its folder. The libraries are pinned in libraries.go and are not required by go.mod.
func moduleDir(module, version string) (string, error) {
	b, err := exec.Command("go", "mod", "download", "-json", module+"@"+version).Output()
	if err != nil {
		return "", fmt.Errorf("go mod download %s@%s: %w", module, version, err)
	}
	var m struct{ Dir string }
	if err := json.Unmarshal(b, &m); err != nil || m.Dir == "" {
		return "", fmt.Errorf("go mod download %s@%s gave %q", module, version, b)
	}
	return m.Dir, nil
}

// tifaModule finds the directory and the version of the Tifa module the app depends on.
func tifaModule() (dir, version string, err error) {
	b, err := exec.Command("go", "list", "-m", "-f", "{{.Dir}}\t{{.Version}}", modulePath).Output()
	if err != nil {
		return "", "", fmt.Errorf("go list -m %s: %w", modulePath, err)
	}
	dir, version, ok := strings.Cut(strings.TrimSpace(string(b)), "\t")
	if !ok || dir == "" || version == "" {
		return "", "", fmt.Errorf("go list -m %s gave %q: is the module required without a replace?", modulePath, b)
	}
	return dir, version, nil
}
