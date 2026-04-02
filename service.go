package store

import (
	firestore "github.com/berrybytes/01cloud-store/firestore"
	"github.com/berrybytes/01cloud-store/mongodb"
	corev1 "k8s.io/api/core/v1"
)

type ServiceCollectionInterface interface {
	Service() ServiceInterface
}

func (c *Store) Service() ServiceInterface {
	if c.isFirestore() {
		return firestore.NewService()
	}
	if isMongo() {
		return mongodb.NewService()
	}
	return nil
}

type ServiceInterface interface {
	StoreServiceData(data *corev1.ServiceList, namespace string) error
	DeleteServiceData(namespace string) error
}
