package pkgdef

import (
	"path"
	"strings"

	"github.com/goritcly/gh-get/internal/github"
)

var archAliases = map[string]string{
	"amd64":       "amd64",
	"x86_64":      "amd64",
	"arm64":       "arm64",
	"aarch64":     "arm64",
	"armhf":       "armhf",
	"armv7":       "armhf",
	"i386":        "i386",
	"i686":        "i386",
	"386":         "i386",
	"arm":         "armhf",
	"armv5":       "armv5",
	"armv6":       "armv6",
	"mips":        "mips",
	"mipsle":      "mipsle",
	"mips64":      "mips64",
	"mips64le":    "mips64le",
	"all":         "all",
	"noarch":      "all",
	"powerpc64le": "powerpc64le",
	"ppc64le":     "powerpc64le",
	"riscv64":     "riscv64",
	"riscv64gc":   "riscv64",
	"s390x":       "s390x",
	"loong64":     "loong64",
}

// Compatible reports whether a release asset name suits the target dpkg
// architecture. Assets without any arch token are assumed universal; "all"
// and "noarch" match everything; a foreign arch token disqualifies.
func Compatible(assetName, arch string) bool {
	lower := strings.ToLower(assetName)
	fields := strings.FieldsFunc(lower, func(r rune) bool {
		return !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '_')
	})
	for _, field := range fields {
		for _, tok := range append([]string{field}, strings.Split(field, "_")...) {
			norm, ok := archAliases[tok]
			if !ok || norm == "all" {
				continue
			}
			if norm != arch {
				return false
			}
		}
	}
	return true
}

// Select filters .deb assets by architecture and an optional glob pattern.
// The pattern may contain {arch} and {version} placeholders.
func Select(assets []github.Asset, arch, pattern, version string) []github.Asset {
	if pattern != "" {
		pattern = strings.ReplaceAll(pattern, "{arch}", arch)
		pattern = strings.ReplaceAll(pattern, "{version}", version)
	}
	var out []github.Asset
	for _, a := range assets {
		if !strings.HasSuffix(strings.ToLower(a.Name), ".deb") {
			continue
		}
		if !Compatible(a.Name, arch) {
			continue
		}
		if pattern != "" {
			if ok, _ := path.Match(pattern, a.Name); !ok {
				continue
			}
		}
		out = append(out, a)
	}
	return out
}
