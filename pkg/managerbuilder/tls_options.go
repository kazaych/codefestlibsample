package managerbuilder

import "crypto/tls"

// DisableHTTP2TLSConfig forces TLS ALPN to HTTP/1.1 only.
func DisableHTTP2TLSConfig(c *tls.Config) {
	c.NextProtos = []string{"http/1.1"}
}

// ManagerTLSOptions returns TLS option callbacks for controller-runtime servers.
// When enableHTTP2 is false, HTTP/2 is disabled; otherwise nil is returned.
func ManagerTLSOptions(enableHTTP2 bool) []func(*tls.Config) {
	if enableHTTP2 {
		return nil
	}
	return []func(*tls.Config){DisableHTTP2TLSConfig}
}
