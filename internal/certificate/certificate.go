package certificate

import (
	"crypto/rsa"
	"crypto/sha1"
	"crypto/tls"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"fmt"
	"strings"
	"time"
)

const LegacyRootThumbprint = "D70CD039051F77C30673B8209FC15EFA650ED52C"

type CertFileAndKeyFile struct {
	Name       string
	Cert       []byte
	PrivateKey []byte
}

type CertificateSubject struct {
	CN string
	OU string
	O  string
	L  string
	S  string
	C  string
}

type Certificate struct {
	Thumbprint string
	Subject    CertificateSubject
}

// Parse validates the signing pair and canonicalizes the certificate chain and key.
func Parse(certPEM, keyPEM []byte) (*CertFileAndKeyFile, error) {
	pair, err := tls.X509KeyPair(certPEM, keyPEM)
	if err != nil {
		return nil, fmt.Errorf("证书与私钥无效或不匹配: %w", err)
	}
	root := pair.Leaf
	if root == nil {
		// Go leaves Leaf unset when GODEBUG=x509keypairleaf=0.
		root, err = x509.ParseCertificate(pair.Certificate[0])
		if err != nil {
			return nil, err
		}
	}
	if !root.BasicConstraintsValid || !root.IsCA || root.KeyUsage&x509.KeyUsageCertSign == 0 {
		return nil, errors.New("证书不具备 CA 签发能力")
	}
	now := time.Now()
	if now.Before(root.NotBefore) || now.After(root.NotAfter) {
		return nil, errors.New("根证书尚未生效或已经过期")
	}
	privateKey, ok := pair.PrivateKey.(*rsa.PrivateKey)
	if !ok {
		return nil, errors.New("根证书需要 RSA 私钥")
	}

	var chain []byte
	for _, der := range pair.Certificate {
		chain = append(chain, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})...)
	}
	return &CertFileAndKeyFile{
		Name: root.Subject.CommonName,
		Cert: chain,
		PrivateKey: pem.EncodeToMemory(&pem.Block{
			Type:  "RSA PRIVATE KEY",
			Bytes: x509.MarshalPKCS1PrivateKey(privateKey),
		}),
	}, nil
}

func Thumbprint(certPEM []byte) (string, error) {
	block, _ := pem.Decode(certPEM)
	if block == nil || block.Type != "CERTIFICATE" {
		return "", errors.New("根证书不是有效的 PEM 证书")
	}
	cert, err := x509.ParseCertificate(block.Bytes)
	if err != nil {
		return "", err
	}
	return derThumbprint(cert.Raw), nil
}

func derThumbprint(der []byte) string {
	return fmt.Sprintf("%X", sha1.Sum(der))
}

var fetchCertificatesForCheck = fetchCertificates

func FetchCertificates() ([]Certificate, error) {
	return fetchCertificates()
}

func CheckHasCertificate(thumbprint string) (bool, error) {
	roots, err := fetchCertificatesForCheck()
	if err != nil {
		return false, err
	}
	for _, root := range roots {
		stored := strings.ReplaceAll(root.Thumbprint, " ", "")
		if strings.EqualFold(stored, thumbprint) {
			return true, nil
		}
	}
	return false, nil
}

func InstallCertificate(publicPEM []byte) error {
	return installCertificate(publicPEM)
}

func RemoveLegacyRoot() error {
	removal := uninstallCertificate(LegacyRootThumbprint)
	present, check := CheckHasCertificate(LegacyRootThumbprint)
	switch {
	case check != nil:
		return errors.Join(removal, check)
	case present:
		return errors.Join(removal, errors.New("旧共享根证书删除后仍在信任库中"))
	default:
		return nil
	}
}
