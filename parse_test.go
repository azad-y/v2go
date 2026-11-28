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

func TestIdentityDistinguishesAccounts(t *testing.T) {
	id := parseCoreIdentity
	if id("vless://uuid@a.com:443#x", "vless") == id("vless://uuid@b.com:443#x", "vless") {
		t.Error("same UUID on two servers counted as one")
	}
	if id("trojan://one@a.com:443", "trojan") == id("trojan://two@a.com:443", "trojan") {
		t.Error("two passwords on one server counted as one")
	}
	if id("vless://uuid@A.com:443?type=ws#one", "vless") != id("vless://uuid@a.com:443#two", "vless") {
		t.Error("renamed copy not recognised")
	}
	plain := "ss://aes-256-gcm:pw@1.2.3.4:8388#a"
	for _, other := range []string{
		"ss://" + base64.StdEncoding.EncodeToString([]byte("aes-256-gcm:pw")) + "@1.2.3.4:8388#b",
		"ss://" + base64.StdEncoding.EncodeToString([]byte("aes-256-gcm:pw@1.2.3.4:8388")) + "#c",
	} {
		if id(plain, "ss") != id(other, "ss") {
			t.Errorf("encodings differ: %q vs %q", id(plain, "ss"), id(other, "ss"))
		}
	}
}

func TestRelabelShadowsocks(t *testing.T) {
	vmess := base64.StdEncoding.EncodeToString([]byte(`{"add":"a.com","port":443,"id":"x"}`))
	for in, want := range map[string]string{
		"ss://uuid@a.com:443?encryption=none&type=ws#n": "vless://uuid@a.com:443?encryption=none&type=ws#n",
		"ss://uuid@a.com:443/?type=tcp&encryption=none": "vless://uuid@a.com:443/?type=tcp&encryption=none",
		"ss://" + vmess + "#name":                       "vmess://" + vmess,
	} {
		if got := sanitizeConfig(in); got != want {
			t.Errorf("sanitizeConfig(%q) = %q, want %q", in, got, want)
		}
	}
	for _, real := range []string{
		"ss://aes-256-gcm:pw@1.2.3.4:8388#a",
		"ss://" + base64.StdEncoding.EncodeToString([]byte("aes-256-gcm:pw")) + "@1.2.3.4:8388?plugin=x",
		"ss://" + base64.StdEncoding.EncodeToString([]byte("aes-256-gcm:pw@1.2.3.4:8388")),
		"ss://password@a.com:443?security=tls",
	} {
		if got := sanitizeConfig(real); got != real {
			t.Errorf("sanitizeConfig changed %q to %q", real, got)
		}
	}
}
