package store

import (
	firestore "github.com/berrybytes/01cloud-store/firestore"
	"github.com/berrybytes/01cloud-store/model"
	"github.com/berrybytes/01cloud-store/mongodb"
)

type EnvironmentLogCollection interface {
	EnvironmentLog() EnvironmentLogInterface
}

func (c *Store) EnvironmentLog() EnvironmentLogInterface {
	if c.isFirestore() {
		return firestore.NewEnvironmentLog()
	}
	if isMongo() {
		return mongodb.NewMongoEnvironmentLog()
	}
	return nil
}

type EnvironmentLogInterface interface {
	StoreEnvironmentLogs(data model.EnvironmentLog) error
	DeleteEnvironmentLogs(namespace string) error
}
