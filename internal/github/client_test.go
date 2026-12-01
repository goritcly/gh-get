package github

import "testing"

func TestParseTarget(t *testing.T) {
	cases := []struct {
		arg     string
		repo    string
		tag     string
		wantErr bool
	}{
		{"sharkdp/bat", "sharkdp/bat", "", false},
		{"cli/cli", "cli/cli", "", false},
		{"https://github.com/sharkdp/bat", "sharkdp/bat", "", false},
		{"https://github.com/sharkdp/bat/releases/tag/v0.24.0", "sharkdp/bat", "v0.24.0", false},
		{"https://github.com/sharkdp/bat/releases/latest", "sharkdp/bat", "", false},
		{"https://gitlab.com/a/b", "", "", true},
		{"bat", "", "", true},
		{"https://github.com/onlyowner", "", "", true},
		{"a/b/c", "", "", true},
	}
	for _, tc := range cases {
		t.Run(tc.arg, func(t *testing.T) {
			repo, tag, err := ParseTarget(tc.arg)
			if (err != nil) != tc.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, tc.wantErr)
			}
			if repo != tc.repo || tag != tc.tag {
				t.Fatalf("got (%q, %q), want (%q, %q)", repo, tag, tc.repo, tc.tag)
			}
		})
	}
}
