package localproxy

import (
	"crypto"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"fmt"
	"math/big"
	"net"
	"strings"
	"sync"
	"time"
)

// LeafCertificates signs and caches server certificates for one proxy session.
type LeafCertificates struct {
	mu      sync.Mutex
	root    *x509.Certificate
	signer  crypto.Signer
	leafKey *ecdsa.PrivateKey
	cache   map[string]*tls.Certificate
}

func NewLeafCertificates(certPEM, keyPEM []byte) (*LeafCertificates, error) {
	pair, err := tls.X509KeyPair(certPEM, keyPEM)
	if err != nil {
		return nil, fmt.Errorf("load proxy root CA: %w", err)
	}
	root, err := x509.ParseCertificate(pair.Certificate[0])
	if err != nil {
		return nil, fmt.Errorf("parse proxy root CA: %w", err)
	}
	if !root.IsCA || (root.KeyUsage != 0 && root.KeyUsage&x509.KeyUsageCertSign == 0) {
		return nil, fmt.Errorf("proxy root certificate cannot sign certificates")
	}
	leafKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, err
	}
	return &LeafCertificates{
		root: root, signer: pair.PrivateKey.(crypto.Signer), leafKey: leafKey,
		cache: make(map[string]*tls.Certificate),
	}, nil
}

// GetCertificate selects the ClientHello name or the hostname from CONNECT.
func (m *LeafCertificates) GetCertificate(connectHost string) func(*tls.ClientHelloInfo) (*tls.Certificate, error) {
	return func(hello *tls.ClientHelloInfo) (*tls.Certificate, error) {
		name := hello.ServerName
		if name == "" {
			name = connectHost
		}
		return m.certificate(name)
	}
}

func (m *LeafCertificates) certificate(name string) (*tls.Certificate, error) {
	name = strings.ToLower(strings.TrimSuffix(name, "."))
	ip := net.ParseIP(name)
	if ip != nil {
		name = ip.String()
	}
	if name == "" {
		return nil, fmt.Errorf("empty leaf certificate hostname")
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.cache == nil {
		return nil, net.ErrClosed
	}
	now := time.Now()
	if cert := m.cache[name]; cert != nil && now.Before(cert.Leaf.NotAfter) {
		return cert, nil
	}
	serial, err := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 128))
	if err != nil {
		return nil, err
	}
	template := &x509.Certificate{
		SerialNumber: serial.Add(serial, big.NewInt(1)),
		Subject:      pkix.Name{CommonName: name},
		NotBefore:    now.Add(-24 * time.Hour),
		NotAfter:     now.Add(90 * 24 * time.Hour),
		KeyUsage:     x509.KeyUsageDigitalSignature,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}
	if ip != nil {
		template.IPAddresses = []net.IP{ip}
	} else {
		template.DNSNames = []string{name}
	}
	der, err := x509.CreateCertificate(rand.Reader, template, m.root, &m.leafKey.PublicKey, m.signer)
	if err != nil {
		return nil, err
	}
	leaf, err := x509.ParseCertificate(der)
	if err != nil {
		return nil, err
	}
	cert := &tls.Certificate{Certificate: [][]byte{der}, PrivateKey: m.leafKey, Leaf: leaf}
	m.cache[name] = cert
	return cert, nil
}

func (m *LeafCertificates) Close() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.cache = nil
	m.root = nil
	m.signer = nil
	m.leafKey = nil
}
