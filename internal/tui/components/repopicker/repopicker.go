// Package repopicker lists the local repos gh-dash can be scoped to, as picker items.
package repopicker

import (
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/dlvhdr/gh-dash/v4/internal/tui/components/picker"
)

const allLabel = "all repos (no repo filter)"

// Repo is a local clone. An empty Name means "no repo scope".
type Repo struct {
	Name string // owner/name
	Path string
}

// ListLocalRepos expands the repoPaths config into the local git clones it points at.
// "owner/*: ~/dir/*" lists every git repo in ~/dir; exact "owner/name: path" entries are kept as is.
func ListLocalRepos(repoPaths map[string]string) []Repo {
	seen := map[string]bool{}
	var repos []Repo
	add := func(name, path string) {
		if !seen[name] {
			seen[name] = true
			repos = append(repos, Repo{Name: name, Path: path})
		}
	}
	for key, val := range repoPaths {
		val = expandHome(val)
		owner, isWildcard := strings.CutSuffix(key, "/*")
		switch {
		case isWildcard && strings.HasSuffix(val, "/*"):
			dir := strings.TrimSuffix(val, "/*")
			entries, err := os.ReadDir(dir)
			if err != nil {
				continue
			}
			for _, e := range entries {
				path := filepath.Join(dir, e.Name())
				if _, err := os.Stat(filepath.Join(path, ".git")); err == nil {
					add(owner+"/"+e.Name(), path)
				}
			}
		case !strings.ContainsAny(key, "*:") && strings.Count(key, "/") == 1:
			add(key, val)
		}
	}
	sort.Slice(repos, func(i, j int) bool { return repos[i].Name < repos[j].Name })
	return repos
}

func expandHome(p string) string {
	if p == "~" || strings.HasPrefix(p, "~/") {
		if home, err := os.UserHomeDir(); err == nil {
			return home + p[1:]
		}
	}
	return p
}

// Items turns repos into picker items, led by an entry that clears the repo scope.
// current is the owner/name of the repo gh-dash is scoped to now, if any.
func Items(repos []Repo, current string) []picker.Item[Repo] {
	items := []picker.Item[Repo]{{Prefix: allLabel}}
	for _, r := range repos {
		owner, name, _ := strings.Cut(r.Name, "/")
		it := picker.Item[Repo]{Prefix: owner + "/", Label: name, Value: r}
		if r.Name == current {
			it.Hint = "current"
		}
		items = append(items, it)
	}
	return items
}
