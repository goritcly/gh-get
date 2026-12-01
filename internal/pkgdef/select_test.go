package pkgdef

import (
	"strconv"
	"testing"

	"github.com/goritcly/gh-get/internal/github"
)

func TestExpandPattern(t *testing.T) {
	cases := []struct {
		name    string
		pat     string
		arch    string
		version string
		level   int
		want    []string
	}{
		{
			"no placeholders", "tool.deb", "amd64", "1.0", 0,
			[]string{"tool.deb"},
		},
		{
			"arch and version", "bat_{version}_{arch}.deb", "amd64", "0.24.0", 0,
			[]string{"bat_0.24.0_amd64.deb"},
		},
		{
			"x86 level 3 descends", "mihomo-linux-{arch}-{x86_level}-v{version}.deb", "amd64", "1.19.34", 3,
			[]string{
				"mihomo-linux-amd64-v3-v1.19.34.deb",
				"mihomo-linux-amd64-v2-v1.19.34.deb",
				"mihomo-linux-amd64-v1-v1.19.34.deb",
			},
		},
		{
			"x86 level 0 skips", "mihomo-linux-{arch}-{x86_level}-v{version}.deb", "amd64", "1.19.34", 0,
			nil,
		},
		{
			"x86 level on arm64 skips", "mihomo-linux-{arch}-{x86_level}-v{version}.deb", "arm64", "1.19.34", 0,
			nil,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := expandPattern(tc.pat, tc.arch, tc.version, tc.level)
			if len(got) != len(tc.want) {
				t.Fatalf("expandPattern = %v, want %v", got, tc.want)
			}
			for i := range got {
				if got[i] != tc.want[i] {
					t.Fatalf("expandPattern[%d] = %q, want %q", i, got[i], tc.want[i])
				}
			}
		})
	}
}

func mihomoAssets() []github.Asset {
	names := []string{
		"mihomo-linux-386-v1.19.34.deb",
		"mihomo-linux-amd64-v1-v1.19.34.deb",
		"mihomo-linux-amd64-v1.19.34.deb",
		"mihomo-linux-amd64-v2-v1.19.34.deb",
		"mihomo-linux-amd64-v3-v1.19.34.deb",
		"mihomo-linux-arm64-v1.19.34.deb",
		"mihomo-linux-armv6-v1.19.34.deb",
		"mihomo-linux-armv7-v1.19.34.deb",
		"mihomo-linux-mips64le-v1.19.34.deb",
		"mihomo-linux-loong64-abi2-v1.19.34.deb",
		"mihomo-linux-ppc64le-v1.19.34.deb",
		"mihomo-linux-riscv64-v1.19.34.deb",
		"mihomo-linux-s390x-v1.19.34.deb",
		"mihomo-linux-amd64-v3-v1.19.34.gz",
		"mihomo-linux-amd64-v3-v1.19.34.rpm",
	}
	out := make([]github.Asset, 0, len(names))
	for i, n := range names {
		out = append(out, github.Asset{Name: n, URL: "u" + strconv.Itoa(i), Size: 10})
	}
	return out
}

func TestSelectMihomoVariants(t *testing.T) {
	patterns := []string{
		"mihomo-linux-{arch}-{x86_level}-v{version}.deb",
		"mihomo-linux-{arch}-v{version}.deb",
	}
	cases := []struct {
		arch  string
		level int
		want  string
	}{
		{"amd64", 4, "mihomo-linux-amd64-v3-v1.19.34.deb"}, // no v4 build, descend to v3
		{"amd64", 3, "mihomo-linux-amd64-v3-v1.19.34.deb"},
		{"amd64", 2, "mihomo-linux-amd64-v2-v1.19.34.deb"},
		{"amd64", 1, "mihomo-linux-amd64-v1-v1.19.34.deb"},
		{"amd64", 0, "mihomo-linux-amd64-v1.19.34.deb"}, // unknown CPU -> base fallback
		{"arm64", 0, "mihomo-linux-arm64-v1.19.34.deb"},
	}
	for _, tc := range cases {
		t.Run(tc.arch+"/level"+strconv.Itoa(tc.level), func(t *testing.T) {
			got := selectWithLevel(mihomoAssets(), tc.arch, patterns, "1.19.34", tc.level)
			if len(got) != 1 {
				t.Fatalf("expected exactly 1 candidate, got %d: %v", len(got), assetNameList(got))
			}
			if got[0].Name != tc.want {
				t.Fatalf("selected %q, want %q", got[0].Name, tc.want)
			}
		})
	}
}

func TestSelectFirstMatchWins(t *testing.T) {
	assets := []github.Asset{
		{Name: "bat_0.24.0_amd64.deb", URL: "u1", Size: 10},
		{Name: "bat_0.24.0_arm64.deb", URL: "u2", Size: 10},
	}
	patterns := []string{"nonexistent_{version}_{arch}.deb", "bat_{version}_{arch}.deb"}
	got := selectWithLevel(assets, "amd64", patterns, "0.24.0", 0)
	if len(got) != 1 || got[0].URL != "u1" {
		t.Fatalf("first-match-wins failed: %v", got)
	}
}
