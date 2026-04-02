package mongodb

import (
	"github.com/berrybytes/01cloud-store/constant"
	v1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

type MongoEvent struct{}

func NewEvent() *MongoEvent {
	return &MongoEvent{}
}

func (c *MongoEvent) StoreEventError(data *metav1.Status) error {
	err := CreateData(constant.CollectionEventLog, data)
	if err != nil {
		return err
	}
	return nil
}

func (c *MongoEvent) StoreEventData(data *v1.Event) error {
	err := CreateData(constant.CollectionEventLog, data)
	if err != nil {
		return err
	}
	return nil
}

func (c *MongoEvent) DeleteEventData(namespace string) error {
	err := DeleteByNamespace(constant.CollectionEventLog, namespace)
	if err != nil {
		return err
	}
	return nil
}
