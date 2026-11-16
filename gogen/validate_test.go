package main

import (
	"strings"
	"testing"
)

func TestValidateOptionsRequiresNameModuleAndTarget(t *testing.T) {
	tests := []struct {
		name string
		opts Options
		want string
	}{
		{name: "missing name", want: "--name", opts: Options{Type: "api", Module: "github.com/tiamxu/demo", Target: t.TempDir()}},
		{name: "missing module", want: "--module", opts: Options{Type: "api", Name: "demo", Target: t.TempDir()}},
		{name: "missing target", want: "--target", opts: Options{Type: "api", Name: "demo", Module: "github.com/tiamxu/demo"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := ValidateOptions(tt.opts); err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("expected %s error, got %v", tt.want, err)
			}
		})
	}
}

func TestValidateOptionsRejectsUnsupportedProjectType(t *testing.T) {
	opts := Options{
		Type:   "web",
		Name:   "demo",
		Module: "github.com/tiamxu/demo",
		Target: t.TempDir(),
	}

	if err := ValidateOptions(opts); err == nil {
		t.Fatal("expected error")
	}
}

func TestParseArgsAcceptsLocalKitReplace(t *testing.T) {
	opts, err := ParseArgs([]string{
		"new",
		"api",
		"--name",
		"demo-api",
		"--module",
		"github.com/tiamxu/demo-api",
		"--target",
		t.TempDir(),
		"--local-kit-replace",
		"--with-db",
	})
	if err != nil {
		t.Fatal(err)
	}
	if !opts.LocalKitReplace {
		t.Fatal("expected local kit replace to be enabled")
	}
	if !opts.WithDB {
		t.Fatal("expected database generation to be enabled")
	}
}

func TestValidateOptionsModuleSemantics(t *testing.T) {
	for _, module := range []string{"github.com/tiamxu/demo", "example.com/demo/v2", "gopkg.in/yaml.v3", "example.com/Demo", "example.com/demo/v20", "gopkg.in/yaml.v0", "gopkg.in/yaml.v3-unstable"} {
		t.Run("valid/"+module, func(t *testing.T) {
			if err := ValidateOptions(Options{Type: "api", Name: "demo", Module: module, Target: t.TempDir()}); err != nil {
				t.Fatal(err)
			}
		})
	}
	for _, module := range []string{" github.com/x/demo", "github.com/x/demo\n", "github.com/x/demo\nrequire evil.com/a v1.0.0", "github.com//demo", "github.com/x/.", "github.com/x/..", "github.com/x/.hidden", "github.com/x/trailing.", "github.com/x/", "localhost/demo", "GitHub.com/x/demo", "-example.com/demo", "example.com/CON", "example.com/com1.txt", "example.com/foo~1", "example.com/a/v1", "example.com/a/v0", "example.com/a/v02", "example.com/a/v2.0", "gopkg.in/yaml", "gopkg.in/yaml.v01", "gopkg.in/yaml.v0-unstable"} {
		t.Run("invalid/"+module, func(t *testing.T) {
			if err := ValidateOptions(Options{Type: "api", Name: "demo", Module: module, Target: t.TempDir()}); err == nil {
				t.Fatal("accepted invalid module")
			}
		})
	}
	for _, name := range []string{" demo", "demo ", "demo\n"} {
		if err := ValidateOptions(Options{Type: "api", Name: name, Module: "example.com/demo", Target: t.TempDir()}); err == nil {
			t.Fatalf("accepted invalid name %q", name)
		}
	}
}

func TestParseArgsRejectsUnconsumedArguments(t *testing.T) {
	for _, extra := range [][]string{{"stray"}, {"stray", "--with-db"}, {"--with-db", "stray"}, {"--", "--with-db"}} {
		args := []string{"new", "api", "--name", "demo", "--module", "example.com/demo", "--target", t.TempDir()}
		if _, err := ParseArgs(append(args, extra...)); err == nil {
			t.Fatalf("accepted unconsumed arguments %q", extra)
		}
	}
}
