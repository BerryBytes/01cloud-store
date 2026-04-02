package store

import (
	firestore "github.com/berrybytes/01cloud-store/firestore"
	"github.com/berrybytes/01cloud-store/model"
	mongodb "github.com/berrybytes/01cloud-store/mongodb"
	corev1 "k8s.io/api/core/v1"
)

type StorageCollectionInterface interface {
	Storage() StorageInterface
}

func (c *Store) Storage() StorageInterface {
	if c.isFirestore() {
		return firestore.NewStorage()
	}
	if isMongo() {
		return mongodb.NewStorage()
	}
	return nil
}

type StorageInterface interface {
	GetStorageState(namespace string) ([]map[string]interface{}, error)
	StorageData(data model.StoragePublish) error
	SetStorageData(namespace string, data *corev1.PersistentVolumeClaimList)
	DeleteStorageData(namespace string) error
	DeleteStorageDataAll(namespace string) error
	DeleteStorageDataById(namespace string, id uint) error
}
