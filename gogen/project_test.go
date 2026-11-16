package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestGenerateBuildsAPIProjects(t *testing.T) {
	if testing.Short() {
		t.Skip("generated project build and tests")
	}
	t.Setenv("GOWORK", "off")
	for _, test := range []struct {
		name   string
		withDB bool
	}{
		{name: "default"},
		{name: "with-db", withDB: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			target := filepath.Join(t.TempDir(), "app")
			if err := Generate(Options{
				Type:   "api",
				Name:   "test-api",
				Module: "example.com/test-api",
				Target: target,
				WithDB: test.withDB,
			}); err != nil {
				t.Fatal(err)
			}
			if _, err := os.Stat(filepath.Join(target, ".gitignore")); err != nil {
				t.Fatalf("generated project ignore rules: %v", err)
			}
			if err := Run(target, "go", "vet", "./..."); err != nil {
				t.Fatal(err)
			}
		})
	}
}
