package fake

type FakeCertificate struct{}

// DeleteCertificateDetail implements store.CertificateInterface
func (*FakeCertificate) DeleteCertificateDetail(namespace string) error {
	var detail []map[string]interface{}
	for _, data := range CertificateDetail {
		if data["namespace"] != namespace {
			detail = append(detail, data)
		}
	}
	CertificateDetail = detail
	return nil
}

// GetCertificateDetail implements store.CertificateInterface
func (*FakeCertificate) GetCertificateDetail(namespace string) ([]map[string]interface{}, error) {
	var detail []map[string]interface{}
	for _, data := range CertificateDetail {
		if data["namespace"] == namespace {
			detail = append(detail, data)
		}
	}
	return detail, nil
}

// StoreCertificateDetail implements store.CertificateInterface
func (*FakeCertificate) StoreCertificateDetail(data map[string]interface{}) error {
	CertificateDetail = append(CertificateDetail, data)
	return nil
}
