package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The table of what Tifa replaces is written in the README of Tifa, and copied by hand to the home
// page and the why page of this site. A copy may leave rows out, but each row it has must read as
// the README of the Tifa this site runs on says.
func TestStackTablesMatchTheReadme(t *testing.T) {
	dir, _, err := tifaModule()
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct{ readme, locale, why string }{
		{"README.md", "en-US", "en-US"},
		{"README.zh-CN.md", "zh-CN", "zh-CN"},
	} {
		b, err := os.ReadFile(filepath.Join(dir, c.readme))
		if err != nil {
			t.Fatal(err)
		}
		want := tableRows(string(b))
		if len(want) == 0 {
			t.Fatalf("%s has no table of what Tifa replaces", c.readme)
		}

		var home struct {
			Home struct {
				Stack struct {
					Rows [][]string `json:"rows"`
				} `json:"stack"`
			} `json:"home"`
		}
		b, err = os.ReadFile(filepath.Join("..", "..", "app", "_locales", c.locale+".json"))
		if err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(b, &home); err != nil {
			t.Fatal(err)
		}
		check(t, "home page "+c.locale, home.Home.Stack.Rows, want, c.readme)

		b, err = os.ReadFile(filepath.Join("..", "..", "content", "pages", c.why, "why.md"))
		if err != nil {
			t.Fatal(err)
		}
		check(t, "why page "+c.why, mapRows(tableRows(string(b))), want, c.readme)
	}
}

func check(t *testing.T, where string, rows [][]string, want map[string][]string, readme string) {
	t.Helper()
	if len(rows) == 0 {
		t.Errorf("%s: no rows found", where)
	}
	for _, r := range rows {
		w, ok := want[r[0]]
		if !ok {
			t.Errorf("%s: row %q is not in the table of %s", where, r[0], readme)
			continue
		}
		if strings.Join(r, " | ") != strings.Join(w, " | ") {
			t.Errorf("%s: row %q is\n  %q\nand %s has\n  %q", where, r[0], r, readme, w)
		}
	}
}

// tableRows reads the rows of the first table whose head names "The usual stack" or "常见的一套",
// by their first cell.
func tableRows(md string) map[string][]string {
	rows := map[string][]string{}
	in := false
	for _, line := range strings.Split(md, "\n") {
		if !strings.HasPrefix(line, "|") {
			if in {
				break
			}
			continue
		}
		cells := strings.Split(strings.Trim(line, "| "), " | ")
		if !in {
			in = len(cells) == 3 && (cells[1] == "The usual stack" || cells[1] == "常见的一套")
			continue
		}
		if len(cells) != 3 || strings.HasPrefix(cells[0], ":--") {
			continue
		}
		rows[cells[0]] = cells
	}
	return rows
}

func mapRows(m map[string][]string) [][]string {
	var out [][]string
	for _, r := range m {
		out = append(out, r)
	}
	return out
}
