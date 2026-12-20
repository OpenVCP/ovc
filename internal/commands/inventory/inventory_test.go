package inventory

import (
	"bytes"
	"strings"
	"testing"
	"testing/fstest"
)

func TestInventory(t *testing.T) {
	sys := fstest.MapFS{
		"block/vda/size":         {Data: []byte("8388608\n")},
		"block/vda/ro":           {Data: []byte("1\n")},
		"class/net/lo/ifindex":   {Data: []byte("1")},
		"class/net/lo/mtu":       {Data: []byte("65536")},
		"class/net/lo/operstate": {Data: []byte("unknown\n")},
	}
	for _, tc := range []struct{ cmd, format, want string }{
		{"st disk list", "json", `[{"name":"vda","readOnly":true,"sizeBytes":4294967296}]`},
		{"st disk info vda", "table", "4294967296"},
		{"net interface list", "yaml", "mtu: 65536"},
		{"net interface info lo", "json", `"state":"unknown"`},
	} {
		var out bytes.Buffer
		if err := Query(sys, &out, tc.format, strings.Fields(tc.cmd)); err != nil || !strings.Contains(out.String(), tc.want) {
			t.Fatal(tc, err, out.String())
		}
	}
	for _, line := range []string{"st disk info ../../etc", "st disk info /dev/vda", "st disk info absent", "st disk info", "st disk list vda", "st osd remove vda", "net interface create lo", "net interface list --yes", "net interface info ."} {
		var out bytes.Buffer
		if Query(sys, &out, "json", strings.Fields(line)) == nil || out.Len() != 0 {
			t.Fatal(line)
		}
	}
	for _, size := range []string{"", "-1", "36028797018963968"} {
		sys["block/vda/size"].Data = []byte(size)
		var out bytes.Buffer
		if Query(sys, &out, "json", strings.Fields("st disk list")) == nil || out.Len() != 0 {
			t.Fatal(size)
		}
	}
}
