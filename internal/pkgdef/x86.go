package pkgdef

import (
	"os"
	"strings"
)

// x86LevelFlags lists the cumulative CPU flag sets for the x86-64 psABI
// microarchitecture levels v1..v4, mirroring mihomo's check_amd64.sh. Each
// entry holds only the flags added at that level; reaching level N implies
// all lower levels passed.
var x86LevelFlags = [][]string{
	{"lm", "cmov", "cx8", "fpu", "fxsr", "mmx", "syscall", "sse2"},
	{"cx16", "lahf_lm", "popcnt", "sse4_1", "sse4_2", "ssse3"},
	{"avx", "avx2", "bmi1", "bmi2", "f16c", "fma", "abm", "movbe", "xsave"},
	{"avx512f", "avx512bw", "avx512cd", "avx512dq", "avx512vl"},
}

// parseX86Level derives the highest x86-64 microarchitecture level (1..4)
// supported by the CPU described in /proc/cpuinfo content. It returns 0 when
// no "flags" line is present (e.g. non-x86 kernels) or the baseline v1 flags
// are missing.
func parseX86Level(cpuinfo string) int {
	var set map[string]bool
	for _, line := range strings.Split(cpuinfo, "\n") {
		k, v, ok := strings.Cut(line, ":")
		if ok && strings.TrimSpace(k) == "flags" {
			set = make(map[string]bool)
			for _, f := range strings.Fields(v) {
				set[f] = true
			}
			break
		}
	}
	if set == nil {
		return 0
	}
	level := 0
	for _, req := range x86LevelFlags {
		for _, f := range req {
			if !set[f] {
				return level
			}
		}
		level++
	}
	return level
}

// x86Level reports the running CPU's x86-64 level for the given dpkg arch.
// It returns 0 for non-amd64 architectures or when /proc/cpuinfo is unreadable,
// which makes {x86_level} patterns fall through to their base fallback.
func x86Level(arch string) int {
	if arch != "amd64" {
		return 0
	}
	data, err := os.ReadFile("/proc/cpuinfo")
	if err != nil {
		return 0
	}
	return parseX86Level(string(data))
}
