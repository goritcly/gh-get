package mirror

import (
	"reflect"
	"testing"

	"github.com/goritcly/gh-get/internal/config"
)

const raw = "https://github.com/sharkdp/bat/releases/download/v0.24.0/bat_0.24.0_amd64.deb"

func TestURLs(t *testing.T) {
	cases := []struct {
		name string
		cfg  config.MirrorConfig
		want []string
	}{
		{
			name: "mirror with direct fallback",
			cfg:  config.MirrorConfig{Mode: "manual", URL: "https://ghfast.top/{url}", Fallback: "direct"},
			want: []string{"https://ghfast.top/" + raw, raw},
		},
		{
			name: "mirror without fallback",
			cfg:  config.MirrorConfig{Mode: "manual", URL: "https://gh-proxy.com/{url}", Fallback: "none"},
			want: []string{"https://gh-proxy.com/" + raw},
		},
		{
			name: "mode off",
			cfg:  config.MirrorConfig{Mode: "off", URL: "https://ghfast.top/{url}", Fallback: "direct"},
			want: []string{raw},
		},
		{
			name: "no mirror configured",
			cfg:  config.MirrorConfig{Mode: "manual", Fallback: "direct"},
			want: []string{raw},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cfg := &config.Config{Mirror: tc.cfg}
			got := URLs(cfg, raw)
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
		})
	}
}
