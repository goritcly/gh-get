package pkgdef

import (
	"path"
	"strconv"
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

// Select filters .deb assets by architecture and an ordered list of glob
// patterns, returning the candidates from the first pattern that matches.
// Patterns may contain {arch}, {version} and {x86_level} placeholders. An
// empty list means "no glob filter" (all arch-compatible .deb assets).
func Select(assets []github.Asset, arch string, patterns []string, version string) []github.Asset {
	return selectWithLevel(assets, arch, patterns, version, x86Level(arch))
}

// selectWithLevel is Select with an explicit CPU level, so tests can exercise
// {x86_level} expansion without reading /proc/cpuinfo.
func selectWithLevel(assets []github.Asset, arch string, patterns []string, version string, level int) []github.Asset {
	if len(patterns) == 0 {
		patterns = []string{""}
	}
	for _, pat := range patterns {
		for _, p := range expandPattern(pat, arch, version, level) {
			if got := selectOne(assets, arch, p); len(got) > 0 {
				return got
			}
		}
	}
	return nil
}

// expandPattern substitutes {arch} and {version}, then expands {x86_level}
// into one pattern per level from the detected CPU level down to v1 (never
// above it, so an older CPU never selects an instruction set it cannot run).
// A pattern with {x86_level} yields nothing when level <= 0 (non-amd64 or
// unknown CPU), letting the next fallback pattern take over.
func expandPattern(pat, arch, version string, level int) []string {
	pat = strings.ReplaceAll(pat, "{arch}", arch)
	pat = strings.ReplaceAll(pat, "{version}", version)
	if !strings.Contains(pat, "{x86_level}") {
		return []string{pat}
	}
	if level <= 0 {
		return nil
	}
	out := make([]string, 0, level)
	for v := level; v >= 1; v-- {
		out = append(out, strings.ReplaceAll(pat, "{x86_level}", "v"+strconv.Itoa(v)))
	}
	return out
}

func selectOne(assets []github.Asset, arch, pattern string) []github.Asset {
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
