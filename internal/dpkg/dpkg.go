package dpkg

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/goritcly/gh-get/internal/config"
)

func Arch() (string, error) {
	out, err := exec.Command("dpkg", "--print-architecture").Output()
	if err != nil {
		return "", fmt.Errorf("dpkg not available (gh-get targets Debian/Ubuntu): %w", err)
	}
	return strings.TrimSpace(string(out)), nil
}

// Info reads Package and Version from a .deb control file.
func Info(debPath string) (name, version string, err error) {
	out, err := exec.Command("dpkg-deb", "-f", debPath, "Package", "Version").Output()
	if err != nil {
		return "", "", fmt.Errorf("not a valid .deb file: %w", err)
	}
	for _, line := range strings.Split(string(out), "\n") {
		if k, v, ok := strings.Cut(line, ":"); ok {
			switch strings.TrimSpace(k) {
			case "Package":
				name = strings.TrimSpace(v)
			case "Version":
				version = strings.TrimSpace(v)
			}
		}
	}
	if name == "" || version == "" {
		return "", "", fmt.Errorf("cannot read Package/Version from %s", debPath)
	}
	return name, version, nil
}

func Install(debPath string) error {
	return runPrivileged("apt-get", "install", "-y", debPath)
}

func Remove(pkg string) error {
	return runPrivileged("apt-get", "remove", "-y", pkg)
}

func Purge(pkg string) error {
	return runPrivileged("apt-get", "purge", "-y", pkg)
}

func InstalledVersion(pkg string) (string, bool) {
	out, err := exec.Command("dpkg-query", "-W", "-f=${Version}", pkg).Output()
	if err != nil {
		return "", false
	}
	v := strings.TrimSpace(string(out))
	return v, v != ""
}

// CompareVersions returns -1/0/1 like strcmp, using dpkg's own version
// comparison so epochs and revisions are handled correctly.
func CompareVersions(a, b string) (int, error) {
	lt, err := compare(a, "lt", b)
	if err != nil {
		return 0, err
	}
	if lt {
		return -1, nil
	}
	eq, err := compare(a, "eq", b)
	if err != nil {
		return 0, err
	}
	if eq {
		return 0, nil
	}
	return 1, nil
}

func compare(a, op, b string) (bool, error) {
	err := exec.Command("dpkg", "--compare-versions", a, op, b).Run()
	if err == nil {
		return true, nil
	}
	var ee *exec.ExitError
	if errors.As(err, &ee) && ee.ExitCode() == 1 {
		return false, nil
	}
	return false, fmt.Errorf("dpkg --compare-versions %s %s %s: %w", a, op, b, err)
}

func runPrivileged(args ...string) error {
	var cmd *exec.Cmd
	if config.IsRoot() {
		cmd = exec.Command(args[0], args[1:]...)
	} else {
		cmd = exec.Command("sudo", args...)
	}
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}
