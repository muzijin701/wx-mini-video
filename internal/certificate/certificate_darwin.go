package certificate

// RunHelper reports whether the arguments belong to a certificate helper.
// macOS handles authorization through the Keychain operations below.
func RunHelper(_ []string) (bool, error) {
	return false, nil
}

func installCertificate(publicPEM []byte) error {
	return macInstallCertificate(publicPEM)
}

func uninstallCertificate(thumbprint string) error {
	return macUninstallCertificate(thumbprint)
}

func fetchCertificates() ([]Certificate, error) {
	return macFetchCertificates()
}
