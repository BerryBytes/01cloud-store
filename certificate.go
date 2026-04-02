package store

import (
	firestore "github.com/berrybytes/01cloud-store/firestore"
	"github.com/berrybytes/01cloud-store/mongodb"
)

type CertificateCollectionInterface interface {
	Certificate() CertificateInterface
}

func (c *Store) Certificate() CertificateInterface {
	if c.isFirestore() {
		return firestore.NewCertificate()
	}
	if isMongo() {
		return mongodb.NewCertificate()
	}
	return nil
}

type CertificateInterface interface {
	StoreCertificateDetail(data map[string]interface{}) error
	GetCertificateDetail(namespace string) ([]map[string]interface{}, error)
	DeleteCertificateDetail(namespace string) error
}
