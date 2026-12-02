package config

import (
	"errors"
	"fmt"
	"net"
	"net/netip"
	"net/url"
	"os"
	"path/filepath"
	"strings"
)

type Config struct {
	Root           string
	Listen         string
	Origin         string
	TrustedProxies []netip.Prefix
	IPHeader       string
	Title          string
	MaxEntries     int
	MaxConnections int
	MaxDownloads   int
}

func Defaults() Config {
	return Config{Listen: "127.0.0.1:25025", IPHeader: "X-Real-IP", Title: "文件索引", MaxEntries: 20000, MaxConnections: 128, MaxDownloads: 16}
}
func (c *Config) Validate() error {
	if c.Root == "" {
		return errors.New("--root is required (a dedicated public files directory)")
	}
	abs, err := filepath.Abs(c.Root)
	if err != nil {
		return err
	}
	c.Root = abs
	if filepath.Dir(abs) == abs {
		return errors.New("sharing filesystem root is forbidden")
	}
	if c.MaxEntries < 1 || c.MaxEntries > 100000 || c.MaxConnections < 1 || c.MaxConnections > 4096 || c.MaxDownloads < 1 || c.MaxDownloads > c.MaxConnections {
		return errors.New("invalid resource limits")
	}
	host, _, err := net.SplitHostPort(c.Listen)
	if err != nil {
		return fmt.Errorf("invalid listen address: %w", err)
	}
	if c.Origin == "" {
		ip, err := netip.ParseAddr(host)
		if err != nil || !ip.IsLoopback() {
			return errors.New("--origin is required for non-loopback listeners")
		}
	} else {
		u, err := url.Parse(c.Origin)
		if err != nil || u.Host == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || u.Path != "" && u.Path != "/" {
			return errors.New("origin must contain only scheme and host")
		}
		if u.Scheme != "https" && !(u.Scheme == "http" && (u.Hostname() == "localhost" || isLoopback(u.Hostname()))) {
			return errors.New("origin must use HTTPS (except localhost)")
		}
		c.Origin = strings.TrimSuffix(u.String(), "/")
	}
	if c.IPHeader != "X-Real-IP" && c.IPHeader != "CF-Connecting-IP" {
		return errors.New("supported IP headers: X-Real-IP or CF-Connecting-IP; normalize X-Forwarded-For in OpenResty")
	}
	for _, p := range c.TrustedProxies {
		if !p.IsValid() || p.Bits() == 0 {
			return errors.New("trusting all IP addresses is forbidden")
		}
	}
	if c.Title == "" || len(c.Title) > 120 {
		return errors.New("title must contain 1..120 bytes")
	}
	// Configuration and source checkouts must not accidentally become the public share.
	for _, name := range []string{"go.mod", ".git", "compose.yaml", "h5ai.db", "config.json"} {
		if _, err := os.Stat(filepath.Join(abs, name)); err == nil {
			return fmt.Errorf("root contains private/application file %q; use a dedicated files directory", name)
		}
	}
	return nil
}
func isLoopback(host string) bool { ip, e := netip.ParseAddr(host); return e == nil && ip.IsLoopback() }
func ParseProxies(value string) ([]netip.Prefix, error) {
	var result []netip.Prefix
	if value == "" {
		return result, nil
	}
	for _, part := range strings.Split(value, ",") {
		p, e := netip.ParsePrefix(strings.TrimSpace(part))
		if e != nil {
			return nil, e
		}
		if p.Bits() == 0 {
			return nil, errors.New("0.0.0.0/0 and ::/0 are not trusted proxy configurations")
		}
		result = append(result, p.Masked())
	}
	return result, nil
}
