package converter

import (
	"bytes"
	"encoding/json"
	"testing"

	xcore "github.com/xtls/xray-core/core"
	xserial "github.com/xtls/xray-core/infra/conf/serial"

	_ "github.com/xtls/xray-core/main/distro/all"
)

// Both spellings found in the wild must yield a configuration xray can start.
func TestWireGuardOutboundStarts(t *testing.T) {
	const key = "bmXOC%2BF1FxEMF9dyiK2H5%2F1SUtzH0JuVo51h2wPfgyo%3D"
	for _, link := range []string{
		"wireguard://" + key + "@162.159.192.1:2408?publickey=" + key +
			"&address=172.16.0.2%2F32&reserved=1%2C2%2C3&mtu=1280&keepalive=5&wnoise=random#x",
		"wireguard://" + key + "@162.159.192.1:2408?publickey=bmXOC+F1FxEMF9dyiK2H5/1SUtzH0JuVo51h2wPfgyo=" +
			"&address=172.16.0.2/32,2606:4700:110::1/128#x",
	} {
		out, err := ConvertLink(link)
		if err != nil {
			t.Fatalf("%s: %v", link, err)
		}
		raw, err := json.Marshal(M{"outbounds": []M{out}})
		if err != nil {
			t.Fatal(err)
		}
		cfg, err := xserial.LoadJSONConfig(bytes.NewReader(raw))
		if err != nil {
			t.Fatalf("xray rejected the config: %v", err)
		}
		instance, err := xcore.New(cfg)
		if err != nil {
			t.Fatalf("xray core: %v", err)
		}
		if err := instance.Start(); err != nil {
			t.Fatalf("xray start: %v", err)
		}
		instance.Close()
	}
}
