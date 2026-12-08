package hosts

import (
	"net"
	"testing"

	"github.com/fschrhunt/rmt/src/config"
)

// TestDefaultListenIsLoopback keeps an unset listener off the local network.
func TestDefaultListenIsLoopback(t *testing.T) {
	address := listenAddress(config.Config{})
	host, port, err := net.SplitHostPort(address)
	if err != nil {
		t.Fatalf("default listener %q: %v", address, err)
	}
	ip := net.ParseIP(host)
	if ip == nil || ip.IsUnspecified() || !ip.IsLoopback() {
		t.Fatalf("default listener %q is not a single loopback address", address)
	}
	if port != "47473" {
		t.Fatalf("default listener port = %q, want 47473", port)
	}
}

// TestConfiguredListenIsPreserved keeps exposing the listener an explicit user choice.
func TestConfiguredListenIsPreserved(t *testing.T) {
	for _, address := range []string{"0.0.0.0:47473", "100.101.102.103:47473", "[::1]:1234", "127.0.0.1:8080"} {
		if got := listenAddress(config.Config{Listen: address}); got != address {
			t.Fatalf("listenAddress(%q) = %q", address, got)
		}
	}
}
