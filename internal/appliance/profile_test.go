package appliance

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDetectProfiles(t *testing.T) {
	path := filepath.Join(t.TempDir(), "os-release")
	if Detect(path) != "" {
		t.Fatal("missing identity")
	}
	for input, want := range map[string]string{
		"ID=openvcp\n":                  "openvcp",
		`ID="openvcp"`:                  "openvcp",
		"ID=openccp\n":                  "openccp",
		`ID="openccp"`:                  "openccp",
		"ID=openvcp-backup":             "openvcp-backup",
		`ID="openvcp-backup"`:           "openvcp-backup",
		"ID=openvcp-observability":      "openvcp-observability",
		`ID="openvcp-observability"`:    "openvcp-observability",
		"NAME=OpenCCP\nID=openccp":      "openccp",
		"ID=alpine":                     "",
		"ID_LIKE=openvcp":               "",
		"ID=openvcp-test":               "",
		"ID=openccp-test":               "",
		"ID=openvcp\nID=openvcp-backup": "",
		"ID=openccp\nID=openvcp":        "",
	} {
		if err := os.WriteFile(path, []byte(input), 0600); err != nil {
			t.Fatal(err)
		}
		if Detect(path) != want {
			t.Fatal(input, Detect(path), want)
		}
	}
}

func TestSurfaceDeniesByDefault(t *testing.T) {
	if Surface("openvcp", []string{"machine", "start", "web01"}) != "" || Surface("openvcp-backup", []string{"mc"}) != "" {
		t.Fatal("established profiles dispatch through their own surfaces")
	}
	for _, cmd := range [][]string{{"ccp", "init"}, {"org", "create", "cliente01"}, {"machine", "start", "web01"}, {"container", "list"}, {"vdc", "list"}, {"tasks"}, {"api"}, {"st", "pool", "create", "lab"}} {
		if got := Surface("openccp", cmd); !strings.Contains(got, "NOT_IMPLEMENTED") {
			t.Fatal(cmd, got)
		}
	}
	for _, cmd := range [][]string{{"login", "root"}, {"tui"}, {"nodes"}, {"ns", "list"}, {"metrics"}} {
		if got := Surface("openccp", cmd); !strings.Contains(got, "indisponível") {
			t.Fatal(cmd, got)
		}
	}
	if got := Surface("openvcp-observability", []string{"machine", "start", "web01"}); !strings.Contains(got, "indisponível") {
		t.Fatal(got)
	}
	if Surface("openvcp-observability", nil) == "" {
		t.Fatal("observability must deny")
	}
}

func TestBannerProfiles(t *testing.T) {
	if !strings.Contains(Banner("openccp"), "Open Cloud Computing Platform") || !strings.Contains(Banner("openccp"), "v0.1.0") {
		t.Fatal(Banner("openccp"))
	}
	if !strings.Contains(Banner("openvcp-observability"), "Observability") {
		t.Fatal(Banner("openvcp-observability"))
	}
	if Banner("openvcp") != "" || Banner("openvcp-backup") != "" || Banner("alpine") != "" {
		t.Fatal("established profiles keep their own help")
	}
}
