package netpolicy

import (
	"context"
	"fmt"
	"net"
	"net/netip"
	"net/url"
	"strings"
	"time"

	"backup-forge-orchestrator/internal/config"
)

func ValidateConvexURL(raw string, cfg config.Config) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", nil
	}
	parsed, err := url.Parse(raw)
	if err != nil {
		return "", fmt.Errorf("convex_url must be a valid URL")
	}
	if parsed.Scheme != "https" {
		return "", fmt.Errorf("convex_url must use https")
	}
	if parsed.User != nil {
		return "", fmt.Errorf("convex_url must not include credentials")
	}
	if parsed.RawQuery != "" || parsed.Fragment != "" {
		return "", fmt.Errorf("convex_url must not include query or fragment")
	}
	host := strings.ToLower(strings.TrimSuffix(parsed.Hostname(), "."))
	if host == "" {
		return "", fmt.Errorf("convex_url host is required")
	}
	if _, ok := cfg.ConvexAllowedHosts[host]; !ok {
		return "", fmt.Errorf("convex_url host is not allowed")
	}
	if !cfg.AllowPrivateConvexURLs && isPrivateTarget(host) {
		return "", fmt.Errorf("convex_url host resolves to a private, local, or link-local address")
	}
	parsed.Scheme = "https"
	parsed.Host = normalizedHost(parsed)
	return parsed.String(), nil
}

func isPrivateTarget(host string) bool {
	switch host {
	case "localhost", "host.docker.internal", "gateway.docker.internal":
		return true
	}
	if strings.HasSuffix(host, ".localhost") || strings.HasSuffix(host, ".local") || !strings.Contains(host, ".") {
		return true
	}
	if ip, err := netip.ParseAddr(host); err == nil {
		return isBlockedIP(ip)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	ips, err := net.DefaultResolver.LookupIPAddr(ctx, host)
	if err != nil {
		return false
	}
	for _, ip := range ips {
		addr, ok := netip.AddrFromSlice(ip.IP)
		if ok && isBlockedIP(addr) {
			return true
		}
	}
	return false
}

func isBlockedIP(ip netip.Addr) bool {
	return ip.IsLoopback() ||
		ip.IsPrivate() ||
		ip.IsLinkLocalUnicast() ||
		ip.IsLinkLocalMulticast() ||
		ip.IsUnspecified() ||
		ip.IsMulticast()
}

func normalizedHost(u *url.URL) string {
	host := strings.ToLower(strings.TrimSuffix(u.Hostname(), "."))
	if port := u.Port(); port != "" {
		return net.JoinHostPort(host, port)
	}
	return host
}
