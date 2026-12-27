package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestConfigDocFullTemplates keeps the complete examples in CONFIG.md valid.
func TestConfigDocFullTemplates(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "CONFIG.md"))
	if err != nil {
		t.Fatalf("read CONFIG.md: %v", err)
	}
	parts := strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "```yaml\n")
	count := 0
	for i, rest := range parts[1:] {
		end := strings.Index(rest, "```")
		if end < 0 {
			t.Fatalf("unterminated yaml block #%d in CONFIG.md", i)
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
			t.Errorf("CONFIG.md full config template #%d does not parse: %v\n%s", count, err, block)
		}
	}
	if count < 6 {
		t.Fatalf("expected at least 6 full config templates in CONFIG.md, found %d", count)
	}
}
