package converter

import "testing"

func TestTrojanPasswordIsKeptVerbatim(t *testing.T) {
	for link, want := range map[string]string{
		"trojan://a+b@h:443":     "a+b",
		"trojan://a%2Bb@h:443":   "a+b",
		"trojan://user:pw@h:443": "user:pw",
	} {
		out, err := ConvertLink(link)
		if err != nil {
			t.Fatalf("%s: %v", link, err)
		}
		if got := out["settings"].(M)["servers"].([]M)[0]["password"]; got != want {
			t.Errorf("%s: password = %q, want %q", link, got, want)
		}
	}
}

func TestMissingUserinfoIsAnError(t *testing.T) {
	for _, link := range []string{"vless://h:443", "trojan://h:443", "hy2://h:443"} {
		if _, err := ConvertLink(link); err == nil {
			t.Errorf("%s: accepted", link)
		}
	}
}
