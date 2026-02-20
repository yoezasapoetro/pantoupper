package tls

import (
	"crypto/tls"
)

// LoadCertificate loads a TLS certificate and private key from the given files.
// Returns a tls.Certificate or an error if loading fails.
func LoadCertificate(certPath, keyPath string) (tls.Certificate, error) {
	return tls.LoadX509KeyPair(certPath, keyPath)
}

// ServerConfig creates a tls.Config suitable for an HTTPS server using the given cert and key.
func ServerConfig(certPath, keyPath string) (*tls.Config, error) {
	cert, err := LoadCertificate(certPath, keyPath)
	if err != nil {
		return nil, err
	}
	return &tls.Config{
		Certificates: []tls.Certificate{cert},
	}, nil
}
