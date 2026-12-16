package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDeprecatedCalls(t *testing.T) {
	root := t.TempDir()
	plugin := filepath.Join(root, "opencode-sample")
	if err := os.MkdirAll(plugin, 0o755); err != nil {
		t.Fatal(err)
	}
	source := "ctx.experimental.generate.text({})\nctx.generate.text({})\n"
	if err := os.WriteFile(filepath.Join(plugin, "sample.ts"), []byte(source), 0o644); err != nil {
		t.Fatal(err)
	}
	vendor := filepath.Join(plugin, "node_modules")
	if err := os.MkdirAll(vendor, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(vendor, "ignored.ts"), []byte("ctx.generate.text({})\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	findings, err := deprecatedCalls(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(findings) != 1 {
		t.Fatalf("got %d findings: %v", len(findings), findings)
	}
	if !strings.Contains(findings[0], "sample.ts:2") {
		t.Fatalf("unexpected finding: %s", findings[0])
	}
}
