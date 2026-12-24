package assets

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

type countingProvider struct {
	ResourceProvider
	listings int
}

func (c *countingProvider) EnumerateFiles(dir string, pattern string, recursive bool) ([]string, error) {
	c.listings++
	return c.ResourceProvider.EnumerateFiles(dir, pattern, recursive)
}

func TestFileNameIndexMatchesEnumerateFiles(t *testing.T) {
	root := t.TempDir()
	for _, name := range []string{
		"pack.mcmeta",
		"assets/skyblock/items/hyperion.json",
		"assets/skyblock/items/swords/hyperion.json",
		"assets/skyblock/items_old/hyperion.json",
		"assets/hypixel_skyblock/items/item/hyperion.json",
		"assets/hypixel_skyblock/models/item/hyperion.json",
	} {
		file := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	directory, err := NewDirectoryResourceProvider(root)
	if err != nil {
		t.Fatal(err)
	}
	provider := &countingProvider{ResourceProvider: directory}
	index := NewFileNameIndex(provider)

	for _, dir := range []string{"", "assets/skyblock/items", "assets/hypixel_skyblock/items", "assets/missing"} {
		for _, name := range []string{"hyperion.json", "pack.mcmeta", "missing.json"} {
			// EnumerateFiles fails for a directory that doesn't exist; both answers mean the file isn't there.
			want, _ := directory.EnumerateFiles(dir, name, true)
			got, err := index.Find(dir, name)
			if err != nil || !slices.Equal(got, want) {
				t.Errorf("Find(%q, %q) = %v, %v; want %v", dir, name, got, err, want)
			}
		}
	}
	if provider.listings != 1 {
		t.Errorf("the pack was listed %d times, want once", provider.listings)
	}
}

func TestFileNameIndexRetriesAFailedListing(t *testing.T) {
	root := filepath.Join(t.TempDir(), "pack")
	provider, err := NewDirectoryResourceProvider(root)
	if err != nil {
		t.Fatal(err)
	}
	index := NewFileNameIndex(provider)
	if _, err := index.Find("", "a.json"); err == nil {
		t.Fatal("Find succeeded in a pack that doesn't exist")
	}
	if err := os.MkdirAll(root, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "a.json"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if got, err := index.Find("", "a.json"); err != nil || len(got) != 1 {
		t.Fatalf("Find after the pack appeared = %v, %v; want one file", got, err)
	}
}
