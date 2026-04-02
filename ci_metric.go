package store

import (
	firestore "github.com/berrybytes/01cloud-store/firestore"
	"github.com/berrybytes/01cloud-store/mongodb"
)

type CIMetricCollectionInterface interface {
	CIMetric() CIMetricInterface
}

func (c *Store) CIMetric() CIMetricInterface {
	if c.isFirestore() {
		return firestore.NewCImetric()
	}
	if isMongo() {
		return mongodb.NewCImetric()
	}
	return nil
}

type CIMetricInterface interface {
	GetCiMetrics(namespace string) (map[string]interface{}, error)
	UpdateMetrics(namespace string, metric string) error
	DeleteMetrics(namespace string) error
}
