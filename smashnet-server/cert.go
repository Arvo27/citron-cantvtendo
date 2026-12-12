package main

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"math/big"
	"os"
	"path/filepath"
	"time"
)

// ensureCertificate creates a self-signed TLS certificate on first run. The Citron fork
// skips certificate verification for redirected Nintendo hosts, so any valid cert works.
func ensureCertificate(dir string) (string, string, error) {
	certFile := filepath.Join(dir, "tls-cert-rsa.pem")
	keyFile := filepath.Join(dir, "tls-key-rsa.pem")
	if _, err := os.Stat(certFile); err == nil {
		if _, err := os.Stat(keyFile); err == nil {
			return certFile, keyFile, nil
		}
	}

	// RSA rather than ECDSA: the most compatible choice for the emulator's TLS backends
	// (SChannel on Windows, OpenSSL elsewhere).
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		return "", "", err
	}
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(time.Now().UnixNano()),
		Subject:      pkix.Name{CommonName: "*.srv.nintendo.net", Organization: []string{"SmashNet"}},
		DNSNames:     []string{"*.srv.nintendo.net", "*.s.n.srv.nintendo.net", "*.n.n.srv.nintendo.net", "localhost"},
		NotBefore:    time.Now().Add(-24 * time.Hour),
		NotAfter:     time.Now().AddDate(10, 0, 0),
		KeyUsage:     x509.KeyUsageDigitalSignature | x509.KeyUsageKeyEncipherment,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		return "", "", err
	}
	kder := x509.MarshalPKCS1PrivateKey(key)
	if err := os.WriteFile(certFile, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}), 0o644); err != nil {
		return "", "", err
	}
	if err := os.WriteFile(keyFile, pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: kder}), 0o600); err != nil {
		return "", "", err
	}
	logf("INFO", "Certificado TLS creado en %s", certFile)
	return certFile, keyFile, nil
}
