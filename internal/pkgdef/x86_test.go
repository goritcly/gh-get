package pkgdef

import (
	"strings"
	"testing"
)

func cpuinfoWithFlags(flags string) string {
	return "processor\t: 0\nvendor_id\t: GenuineIntel\nflags\t\t: " + flags + "\nbogomips\t: 100\n"
}

func flagsUpTo(level int) string {
	var all []string
	for i := 0; i < level && i < len(x86LevelFlags); i++ {
		all = append(all, x86LevelFlags[i]...)
	}
	return strings.Join(all, " ")
}

func TestParseX86Level(t *testing.T) {
	cases := []struct {
		name    string
		cpuinfo string
		want    int
	}{
		{"empty", "", 0},
		{"no flags line", "processor\t: 0\nvendor_id\t: ARM\n", 0},
		{"arm features not flags", "processor\t: 0\nFeatures\t: fp asimd evtstrm aes\n", 0},
		{"v1", cpuinfoWithFlags(flagsUpTo(1)), 1},
		{"v2", cpuinfoWithFlags(flagsUpTo(2)), 2},
		{"v3", cpuinfoWithFlags(flagsUpTo(3)), 3},
		{"v4", cpuinfoWithFlags(flagsUpTo(4)), 4},
		{"v3 missing avx2 falls to v2", cpuinfoWithFlags(strings.ReplaceAll(flagsUpTo(3), "avx2 ", "")), 2},
		{"partial v4 only avx512f stays v3", cpuinfoWithFlags(flagsUpTo(3) + " avx512f"), 3},
		{"baseline missing sse2 is v0", cpuinfoWithFlags(strings.ReplaceAll(flagsUpTo(1), "sse2", "")), 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := parseX86Level(tc.cpuinfo); got != tc.want {
				t.Fatalf("parseX86Level = %d, want %d", got, tc.want)
			}
		})
	}
}
