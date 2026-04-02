package store

import (
	firestore "github.com/berrybytes/01cloud-store/firestore"
	"github.com/berrybytes/01cloud-store/model"
	"github.com/berrybytes/01cloud-store/mongodb"
)

type PodStateCollectionInterface interface {
	PodState() PodStateInterface
}

func (c *Store) PodState() PodStateInterface {
	if c.isFirestore() {
		return firestore.NewPodState()
	}
	if isMongo() {
		return mongodb.NewMongoPodState()
	}
	return nil
}

type PodStateInterface interface {
	GetAddOnState(namespace string) ([]map[string]interface{}, error)
	GetEnvironmentState(namespace string) ([]map[string]interface{}, string, bool, error)
	GetPodStatus(namespace string) ([]map[string]interface{}, error)
	StorePodData(data model.PodLogsData)
	DeletePodState(namespace string) []map[string]interface{}
	DeletePodData(namespace string) error
	StorePodState(i int, data *model.EnvironmentState) error
	StorePodEventData(i int, data *model.PodEvent) error
}
