package repopicker

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestListLocalRepos(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"smsc", "otaaas"} {
		require.NoError(t, os.MkdirAll(filepath.Join(dir, "onomondo", name, ".git"), 0o755))
	}
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "onomondo", "not-a-repo"), 0o755))

	got := ListLocalRepos(map[string]string{
		"onomondo/*":     filepath.Join(dir, "onomondo") + "/*",
		"dlvhdr/gh-dash": "/src/gh-dash",
		":owner/:repo":   "/ignored/:owner/:repo",
		"missing/*":      filepath.Join(dir, "nope") + "/*",
	})

	require.Equal(t, []Repo{
		{Name: "dlvhdr/gh-dash", Path: "/src/gh-dash"},
		{Name: "onomondo/otaaas", Path: filepath.Join(dir, "onomondo", "otaaas")},
		{Name: "onomondo/smsc", Path: filepath.Join(dir, "onomondo", "smsc")},
	}, got)
}

func TestItems(t *testing.T) {
	repos := []Repo{{Name: "dlvhdr/gh-dash", Path: "/a"}, {Name: "onomondo/smsc", Path: "/b"}}
	items := Items(repos, "onomondo/smsc")

	require.Len(t, items, 3)
	require.Equal(t, allLabel, items[0].Prefix)
	require.Equal(t, Repo{}, items[0].Value, "first item clears the repo scope")
	require.Equal(t, "dlvhdr/", items[1].Prefix)
	require.Equal(t, "gh-dash", items[1].Label)
	require.Empty(t, items[1].Hint)
	require.Equal(t, "current", items[2].Hint)
	require.Equal(t, repos[1], items[2].Value)
}
