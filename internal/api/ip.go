package api

import (
	"net"
	"net/http"
	"net/netip"
	"strings"
)

// rangosCloudflare son los de cloudflare.com/ips-v4 y /ips-v6 (revisados el 2026-12-04); Cloudflare los cambia muy rara vez.
var rangosCloudflare = prefijos(
	"173.245.48.0/20", "103.21.244.0/22", "103.22.200.0/22", "103.31.4.0/22", "141.101.64.0/18", "108.162.192.0/18",
	"190.93.240.0/20", "188.114.96.0/20", "197.234.240.0/22", "198.41.128.0/17", "162.158.0.0/15", "104.16.0.0/13",
	"104.24.0.0/14", "172.64.0.0/13", "131.0.72.0/22",
	"2400:cb00::/32", "2606:4700::/32", "2803:f800::/32", "2405:b500::/32", "2405:8100::/32", "2a06:98c0::/29", "2c0f:f248::/32",
)

func prefijos(lista ...string) []netip.Prefix {
	out := make([]netip.Prefix, len(lista))
	for i, p := range lista {
		out[i] = netip.MustParsePrefix(p)
	}
	return out
}

// ipDe da la IP con la que se cuentan las conexiones:
//   - sin proxy, la de la conexión;
//   - con proxy confiable, la última de X-Forwarded-For (la que puso Traefik);
//   - si esa es de Cloudflare, la de CF-Connecting-IP, que es la del jugador.
//
// IPv6 se agrupa por /64, que es lo que tiene una sola casa.
func (m *manejador) ipDe(r *http.Request) string {
	ip, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		ip = r.RemoteAddr
	}
	if m.acceso.ProxyConfiable {
		if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
			partes := strings.Split(xff, ",")
			ip = strings.TrimSpace(partes[len(partes)-1])
		}
		if cf := strings.TrimSpace(r.Header.Get("CF-Connecting-IP")); cf != "" && deCloudflare(ip) {
			ip = cf
		}
	}
	return grupo(ip)
}

func deCloudflare(ip string) bool {
	a, err := netip.ParseAddr(ip)
	if err != nil {
		return false
	}
	a = a.Unmap()
	for _, p := range rangosCloudflare {
		if p.Contains(a) {
			return true
		}
	}
	return false
}

func grupo(ip string) string {
	a, err := netip.ParseAddr(ip)
	if err != nil {
		return ip
	}
	a = a.Unmap()
	if a.Is4() {
		return a.String()
	}
	p, _ := a.Prefix(64)
	return p.String()
}
