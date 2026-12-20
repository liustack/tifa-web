package docs

import (
	"strings"
	"testing"

	"github.com/liustack/tifa/tifatest"

	tifaweb "github.com/liustack/tifa-web"
)

func TestTreeFollowsTheLanguage(t *testing.T) {
	tifatest.LoadContent(t)
	en, zh := BuildTree(tifaweb.TifaDocs, "en-US"), BuildTree(tifaweb.TifaDocs, tifaweb.Chinese)
	if len(en.Children) == 0 || len(en.Children) != len(zh.Children) {
		t.Fatalf("the trees have %d and %d sections", len(en.Children), len(zh.Children))
	}
	if en.Children[0].Name != "Start" || zh.Children[0].Name != "开始" {
		t.Errorf("first sections: %q and %q", en.Children[0].Name, zh.Children[0].Name)
	}
	if en.Children[0].Children[0].URL != zh.Children[0].Children[0].URL {
		t.Errorf("the pages are at different URLs: %q and %q", en.Children[0].Children[0].URL, zh.Children[0].Children[0].URL)
	}
}

func TestLibraryTreesHaveTheirNameAndAddress(t *testing.T) {
	tifatest.LoadContent(t)
	for _, a := range tifaweb.Areas {
		for _, language := range []string{"en-US", tifaweb.Chinese} {
			tree := BuildTree(a, language)
			if tree.Name != a.Name || len(tree.Children) == 0 {
				t.Fatalf("%s %s: tree %q with %d sections", a.Slug, language, tree.Name, len(tree.Children))
			}
			first := tree.Children[0].Children[0].URL
			if !strings.HasPrefix(first, a.Base+"/") || first != a.URL(a.First()) {
				t.Errorf("%s %s: first page %q, want %q", a.Slug, language, first, a.URL(a.First()))
			}
		}
	}
}
