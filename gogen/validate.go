package main

import (
	"fmt"
	"regexp"
	"strings"
)

var (
	projectNamePattern     = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*$`)
	modulePathPattern      = regexp.MustCompile(`^[A-Za-z0-9._~/-]+$`)
	moduleDomainPattern    = regexp.MustCompile(`^[a-z0-9.-]+$`)
	moduleShortNamePattern = regexp.MustCompile(`~[0-9]+$`)
	moduleVersionPattern   = regexp.MustCompile(`^v[0-9.]+$`)
	gopkgVersionPattern    = regexp.MustCompile(`\.v(0|[1-9][0-9]*)(-unstable)?$`)
)

func ValidateOptions(opts Options) error {
	if opts.Type != "api" {
		return fmt.Errorf("unsupported project type %q, only api is supported", opts.Type)
	}
	name := strings.TrimSpace(opts.Name)
	if name == "" {
		return fmt.Errorf("--name is required")
	}
	if name != opts.Name || !projectNamePattern.MatchString(name) || strings.ContainsAny(name, `/\`) {
		return fmt.Errorf("--name must be a project name, not a path")
	}
	module := strings.TrimSpace(opts.Module)
	if module == "" {
		return fmt.Errorf("--module is required")
	}
	if module != opts.Module || !validModulePath(module) {
		return fmt.Errorf("--module must be a valid go module path")
	}
	if strings.TrimSpace(opts.Target) == "" {
		return fmt.Errorf("--target is required")
	}
	return nil
}

func validModulePath(module string) bool {
	if !modulePathPattern.MatchString(module) {
		return false
	}
	parts := strings.Split(module, "/")
	domain := parts[0]
	if !moduleDomainPattern.MatchString(domain) || !strings.Contains(domain, ".") || strings.HasPrefix(domain, "-") {
		return false
	}
	for _, part := range parts {
		if part == "" || strings.HasPrefix(part, ".") || strings.HasSuffix(part, ".") {
			return false
		}
		short, _, _ := strings.Cut(part, ".")
		upper := strings.ToUpper(short)
		switch upper {
		case "CON", "PRN", "AUX", "NUL":
			return false
		}
		if len(upper) == 4 && (strings.HasPrefix(upper, "COM") || strings.HasPrefix(upper, "LPT")) && upper[3] >= '1' && upper[3] <= '9' {
			return false
		}
		if moduleShortNamePattern.MatchString(short) {
			return false
		}
	}
	if strings.HasPrefix(module, "gopkg.in/") {
		version := gopkgVersionPattern.FindStringSubmatch(module)
		return version != nil && !(version[1] == "0" && version[2] != "")
	}
	last := parts[len(parts)-1]
	if len(parts) > 1 && moduleVersionPattern.MatchString(last) {
		return !strings.Contains(last, ".") && last[1] != '0' && last != "v1"
	}
	return true
}
