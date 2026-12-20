package appliance

import (
	"os"
	"strings"
)

// Detect reports the appliance profile from /etc/os-release. Unknown or
// duplicated identities are refused; each profile owns one command surface.
func Detect(path string) string {
	data, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	id := ""
	for _, line := range strings.Split(string(data), "\n") {
		if !strings.HasPrefix(line, "ID=") {
			continue
		}
		if id != "" {
			return ""
		}
		switch line {
		case "ID=openvcp", `ID="openvcp"`:
			id = "openvcp"
		case "ID=openccp", `ID="openccp"`:
			id = "openccp"
		case "ID=openvcp-backup", `ID="openvcp-backup"`:
			id = "openvcp-backup"
		case "ID=openvcp-observability", `ID="openvcp-observability"`:
			id = "openvcp-observability"
		default:
			return ""
		}
	}
	return id
}

// openccpNamespaces lists the OVC namespaces planned for the OpenCCP profile
// after canonical aliasing (mc→machine, ct→container, bk→backup,
// task/ev/audit list→tasks/events/audit). None is implemented yet.
var openccpNamespaces = map[string]bool{
	"api": true, "app": true, "audit": true, "backup": true, "billing": true,
	"catalog": true, "ccp": true, "cluster": true, "container": true, "dr": true,
	"edge": true, "ev": true, "events": true, "federation": true, "fw": true,
	"iam": true, "image": true, "ipam": true, "k8s": true, "lb": true,
	"machine": true, "market": true, "meter": true, "nat": true, "net": true,
	"obs": true, "org": true, "plan": true, "policy": true, "pool": true,
	"provider": true, "pvdc": true, "quota": true, "region": true, "role": true,
	"st": true, "task": true, "tasks": true, "vdc": true, "vpn": true,
	"zone": true,
}

// Surface reports the explicit refusal for a profile whose command surface is
// not delivered yet. Unimplemented features are never silent. Established
// profiles dispatch through their own surfaces and receive "".
func Surface(id string, args []string) string {
	switch id {
	case "openccp":
		if len(args) > 0 && openccpNamespaces[args[0]] {
			return "NOT_IMPLEMENTED no OpenCCP — comandos cloud a partir do v0.1.0 (Cloud Foundation)"
		}
		return "comando indisponível no perfil OpenCCP"
	case "openvcp-observability":
		return "comando indisponível no perfil OpenVCP Observability — appliance em desenvolvimento"
	}
	return ""
}

// Banner is the minimal help of a profile without a command surface yet.
func Banner(id string) string {
	switch id {
	case "openccp":
		return "OpenCCP — Open Cloud Computing Platform\n  ovc version\n  ovc hw cpu info | ovc hw memory info\n  ovc sys uptime | ovc sys hostname get\n  Comandos cloud a partir do v0.1.0 (Cloud Foundation)"
	case "openvcp-observability":
		return "OpenVCP Observability\n  ovc version\n  ovc hw cpu info | ovc hw memory info\n  ovc sys uptime | ovc sys hostname get\n  Comandos de observabilidade no roadmap do appliance"
	}
	return ""
}
