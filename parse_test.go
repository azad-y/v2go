package main

import (
	"encoding/base64"
	"testing"
)

func TestDecodeBase64Variants(t *testing.T) {
	want := "a?>~~~"
	for _, in := range []string{
		base64.StdEncoding.EncodeToString([]byte(want)) + "\n",
		base64.RawURLEncoding.EncodeToString([]byte(want)),
		"YT8+\r\nfn5+\r\n",
	} {
		if got, err := decodeBase64([]byte(in)); err != nil || got != want {
			t.Errorf("decodeBase64(%q) = %q, %v", in, got, err)
		}
	}
}

func TestGetHostPortLegacyShadowsocks(t *testing.T) {
	link := "ss://" + base64.StdEncoding.EncodeToString([]byte("aes-256-gcm:p@ss@1.2.3.4:8388")) + "#x"
	if host, port := getHostPort(link, "ss"); host != "1.2.3.4" || port != "8388" {
		t.Errorf("got %q %q", host, port)
	}
}

func TestStatsDoNotCountSSRAsSS(t *testing.T) {
	stats := calculateStats([]string{"ssr://abc"})
	if stats["ssr"] != 1 || stats["ss"] != 0 {
		t.Errorf("stats = %v", stats)
	}
}

func TestSanitizeNormalisesHysteria2(t *testing.T) {
	if got := sanitizeConfig("hysteria2://a@h:1"); got != "hy2://a@h:1" {
		t.Errorf("got %q", got)
	}
}
