package cmd

import (
	"bytes"
	"strings"
	"testing"
)

func TestWriteAppList(t *testing.T) {
	var out bytes.Buffer
	err := writeAppList(&out, []byte(`{"data":{
		"zed":{"status":"exited","compose":{"services":{"b":{"image":"img:b"},"a":{"image":"img:a"},"c":{}}}},
		"app":{"status":"running","compose":{"services":{"web":{"image":"nginx"}}},
			"store_info":{"scheme":"https","hostname":"nas","port_map":"8080","index":"/ui","description":{"en_us":"A web app"}}}
	}}`))
	if err != nil {
		t.Fatal(err)
	}

	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 4 {
		t.Fatal(out.String())
	}
	for i, want := range [][]string{
		2: {"app", "running", "https://nas:8080/ui", "nginx", "A web app"},
		3: {"zed", "exited", "n/a", "img:a,img:b", "(not a CasaOS compose app)"},
	} {
		for _, w := range want {
			if !strings.Contains(lines[i], w) {
				t.Errorf("line %q lacks %q", lines[i], w)
			}
		}
	}
}
