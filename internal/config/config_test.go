package config

import (
	"testing"
)

func TestRejectTrustAll(t *testing.T) {
	for _, value := range []string{"0.0.0.0/0", "::/0", "127.0.0.1/32,::/0"} {
		if _, e := ParseProxies(value); e == nil {
			t.Errorf("accepted %q", value)
		}
	}
	if p, e := ParseProxies("127.0.0.1/32,::1/128"); e != nil || len(p) != 2 {
		t.Fatal(p, e)
	}
}
func TestOrigins(t *testing.T) {
	for _, origin := range []string{"http://files.example.com", "https://user:pass@files.example.com", "https://files.example.com/path", "https://files.example.com?token=secret", "https://files.example.com#x"} {
		c := Defaults()
		c.Root = t.TempDir()
		c.Origin = origin
		if c.Validate() == nil {
			t.Error("accepted", origin)
		}
	}
	for _, origin := range []string{"https://files.example.com", "http://127.0.0.1:25025"} {
		c := Defaults()
		c.Root = t.TempDir()
		c.Origin = origin
		if e := c.Validate(); e != nil {
			t.Error(origin, e)
		}
	}
	c := Defaults()
	c.Root = t.TempDir()
	c.Listen = "0.0.0.0:25025"
	if c.Validate() == nil {
		t.Fatal("public listener requires explicit origin")
	}
}
