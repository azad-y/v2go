package converter

import (
	"encoding/base64"
	"fmt"
	"net/url"
	"strconv"
	"strings"
)

// parseWireGuard converts wireguard://PRIVATEKEY@host:port?publickey=...
// links. Client-specific noise options (wnoise, ifp, ...) have no xray
// equivalent and are ignored here; the published link keeps them.
func parseWireGuard(link string) (M, error) {
	u, err := url.Parse(link)
	if err != nil {
		return nil, err
	}
	if _, err := parsePort(u.Port()); err != nil {
		return nil, err
	}
	secret := userInfo(u)
	if secret == "" {
		return nil, fmt.Errorf("missing private key")
	}

	// Keys are base64, so a literal '+' must not turn into a space.
	params, err := url.ParseQuery(strings.ReplaceAll(u.RawQuery, "+", "%2B"))
	if err != nil {
		return nil, err
	}
	public := first(params, "publickey", "publicKey")
	if public == "" {
		return nil, fmt.Errorf("missing public key")
	}

	peer := M{
		"publicKey": public,
		"endpoint":  u.Host,
	}
	if v := first(params, "presharedkey", "preSharedKey"); v != "" {
		peer["preSharedKey"] = v
	}
	if v, err := strconv.Atoi(first(params, "keepalive")); err == nil && v > 0 {
		peer["keepAlive"] = v
	}

	var addresses []string
	for _, a := range strings.Split(first(params, "address", "ip"), ",") {
		if a = strings.TrimSpace(a); a != "" {
			addresses = append(addresses, a)
		}
	}

	settings := M{
		"secretKey":      secret,
		"peers":          []M{peer},
		"noKernelTun":    true,
		"domainStrategy": "ForceIPv4",
	}
	if len(addresses) > 0 {
		settings["address"] = addresses
	}
	if v, err := strconv.Atoi(first(params, "mtu")); err == nil && v > 0 {
		settings["mtu"] = v
	}
	if v := first(params, "reserved"); v != "" {
		reserved, err := parseReserved(v)
		if err != nil {
			return nil, err
		}
		settings["reserved"] = reserved
	}

	return M{"protocol": "wireguard", "tag": "proxy", "settings": settings}, nil
}

// parseReserved reads the three WARP "reserved" bytes, written either as
// "1,2,3" or as base64.
func parseReserved(s string) ([]byte, error) {
	var out []byte
	if strings.Contains(s, ",") {
		for _, part := range strings.Split(s, ",") {
			n, err := strconv.ParseUint(strings.TrimSpace(part), 10, 8)
			if err != nil {
				return nil, fmt.Errorf("invalid reserved: %s", s)
			}
			out = append(out, byte(n))
		}
	} else {
		b, err := base64.StdEncoding.DecodeString(s)
		if err != nil {
			return nil, fmt.Errorf("invalid reserved: %s", s)
		}
		out = b
	}
	if len(out) != 3 {
		return nil, fmt.Errorf("reserved must be 3 bytes")
	}
	return out, nil
}
