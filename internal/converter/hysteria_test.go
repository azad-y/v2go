package converter

import (
	"bytes"
	"encoding/json"
	"testing"

	xserial "github.com/xtls/xray-core/infra/conf/serial"

	_ "github.com/xtls/xray-core/main/distro/all"
)

// A Hysteria2 server speaks its own protocol, so the outbound must be xray's
// "hysteria" one, and xray must accept the generated configuration.
func TestHysteria2Outbound(t *testing.T) {
	for _, link := range []string{
		"hy2://secret@example.com:443",
		"hysteria2://secret@1.2.3.4:443?sni=example.com&obfs=salamander&obfs-password=pw",
	} {
		out, err := ConvertLink(link)
		if err != nil {
			t.Fatalf("%s: %v", link, err)
		}
		if out["protocol"] != "hysteria" {
			t.Errorf("%s: protocol = %v", link, out["protocol"])
		}
		raw, err := json.Marshal(M{"outbounds": []M{out}})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := xserial.LoadJSONConfig(bytes.NewReader(raw)); err != nil {
			t.Errorf("%s: xray rejected the config: %v", link, err)
		}
	}
}
