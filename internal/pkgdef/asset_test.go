package pkgdef

import (
	"testing"

	"github.com/goritcly/gh-get/internal/github"
)

func TestCompatible(t *testing.T) {
	cases := []struct {
		name string
		arch string
		want bool
	}{
		{"bat_0.24.0_amd64.deb", "amd64", true},
		{"bat_0.24.0_amd64.deb", "arm64", false},
		{"bat_0.24.0_arm64.deb", "arm64", true},
		{"bat_0.24.0_all.deb", "amd64", true},
		{"tool_1.0_noarch.deb", "arm64", true},
		{"tool-1.0-x86_64.deb", "amd64", true},
		{"tool-1.0-aarch64.deb", "arm64", true},
		{"tool-1.0-aarch64.deb", "amd64", false},
		{"tool_1.0_i386.deb", "i386", true},
		{"tool_1.0_i686.deb", "i386", true},
		{"tool_1.0_armhf.deb", "amd64", false},
		{"mihomo-linux-386-v1.19.34.deb", "amd64", false},
		{"mihomo-linux-armv6-v1.19.34.deb", "arm64", false},
		{"mihomo-linux-armv7-v1.19.34.deb", "arm64", false},
		{"mihomo-linux-mips64le-v1.19.34.deb", "amd64", false},
		{"mihomo-linux-amd64-v3-v1.19.34.deb", "amd64", true},
		{"mihomo-linux-arm64-v1.19.34.deb", "arm64", true},
		{"mihomo-linux-loong64-abi2-v1.19.34.deb", "amd64", false},
		{"mihomo-linux-ppc64le-v1.19.34.deb", "amd64", false},
		{"installer_1.0.deb", "amd64", true},
		{"small-tool_1.0.deb", "amd64", true},
		{"tool_1.0.deb", "amd64", true},
	}
	for _, tc := range cases {
		t.Run(tc.name+"/"+tc.arch, func(t *testing.T) {
			if got := Compatible(tc.name, tc.arch); got != tc.want {
				t.Fatalf("Compatible(%q, %q) = %v, want %v", tc.name, tc.arch, got, tc.want)
			}
		})
	}
}

func TestSelect(t *testing.T) {
	assets := []github.Asset{
		{Name: "bat_0.24.0_amd64.deb", URL: "u1", Size: 10},
		{Name: "bat_0.24.0_arm64.deb", URL: "u2", Size: 10},
		{Name: "bat_0.24.0_amd64.buildinfo", URL: "u3"},
		{Name: "bat-v0.24.0-x86_64-unknown-linux-musl.tar.gz", URL: "u4"},
		{Name: "bat_0.24.0_all.deb", URL: "u5", Size: 10},
	}
	got := Select(assets, "amd64", nil, "0.24.0")
	if len(got) != 2 || got[0].Name != "bat_0.24.0_amd64.deb" || got[1].Name != "bat_0.24.0_all.deb" {
		t.Fatalf("unexpected selection: %v", got)
	}
	got = Select(assets, "amd64", []string{"bat_{version}_{arch}.deb"}, "0.24.0")
	if len(got) != 1 || got[0].URL != "u1" {
		t.Fatalf("pattern selection failed: %v", got)
	}
	got = Select(assets, "arm64", []string{"bat_*_{arch}.deb"}, "0.24.0")
	if len(got) != 1 || got[0].URL != "u2" {
		t.Fatalf("glob selection failed: %v", got)
	}
}
