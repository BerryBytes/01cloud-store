package store

import (
	firestore "github.com/berrybytes/01cloud-store/firestore"
	mongodb "github.com/berrybytes/01cloud-store/mongodb"
)

type ActivityCollectionInterface interface {
	Activity() ActivityInterface
}

func (c *Store) Activity() ActivityInterface {
	if c.isFirestore() {
		return firestore.NewActivity()
	}
	if isMongo() {
		return mongodb.NewMongoActivity()
	}
	return nil
}

type ActivityInterface interface {
	GetActivityLog(namespace, objectName string, offset uint64, limit uint64) ([]map[string]interface{}, error)
}
