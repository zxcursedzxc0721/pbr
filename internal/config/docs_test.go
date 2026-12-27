package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestConfigDocFullTemplates keeps the complete examples in docs/en and docs/ru valid.
func TestConfigDocFullTemplates(t *testing.T) {
	for _, lang := range []string{"en", "ru"} {
		dir := filepath.Join("..", "..", "docs", lang)
		entries, err := os.ReadDir(dir)
		if err != nil {
			t.Fatalf("read docs/%s: %v", lang, err)
		}
		count := 0
		for _, entry := range entries {
			if entry.IsDir() || filepath.Ext(entry.Name()) != ".md" {
				continue
			}
			path := filepath.Join(dir, entry.Name())
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatalf("read %s: %v", path, err)
			}
			parts := strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "```yaml\n")
			for i, rest := range parts[1:] {
				end := strings.Index(rest, "```")
				if end < 0 {
					t.Fatalf("unterminated yaml block #%d in docs/%s/%s", i, lang, entry.Name())
				}
				block := strings.TrimSpace(rest[:end])
				if !strings.HasPrefix(block, "engine:") ||
					!strings.Contains(block, "\nproxies:") ||
					!strings.Contains(block, "\nrules:") ||
					strings.Contains(block, "\n  ...") {
					continue
				}
				count++
				if _, err := Parse([]byte(block)); err != nil {
					t.Errorf("docs/%s/%s full config template #%d does not parse: %v\n%s", lang, entry.Name(), count, err, block)
				}
			}
		}
		if count < 6 {
			t.Errorf("expected at least 6 full config templates in docs/%s, found %d", lang, count)
		}
	}
}
