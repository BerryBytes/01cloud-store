package firestore

import (
	"fmt"

	"cloud.google.com/go/firestore"
	"github.com/berrybytes/01cloud-store/constant"
	log "github.com/sirupsen/logrus"
	v1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

type FireEvent struct {
	client *firestore.Client
}

func NewEvent() *FireEvent {
	return &FireEvent{
		client: FireStoreClient(),
	}
}

func (c *FireEvent) StoreEventError(data *metav1.Status) error {
	cName := fmt.Sprintf("%s-%s", gCloudNS, constant.CollectionEventLog)
	err := Save(cName, data)
	if err != nil {
		log.Error("Store :: ", err)
		return err
	}
	return nil
}

func (c *FireEvent) StoreEventData(data *v1.Event) error {
	cName := fmt.Sprintf("%s-%s", gCloudNS, constant.CollectionEventLog)
	err := Save(cName, data)
	if err != nil {
		log.Error("Store :: ", err)
		return err
	}
	return nil
}

func (c *FireEvent) DeleteEventData(namespace string) error {
	cName := fmt.Sprintf("%s-%s", gCloudNS, constant.CollectionEventLog)
	err := DeleteAll(cName, namespace)
	if err != nil {
		log.Error("Store :: ", err)
		return nil
	}
	// k8s events store their namespace under metadata.namespace.
	if err := DeleteWhere(cName, "metadata.namespace", namespace); err != nil {
		log.Error("Store :: ", err)
	}
	return nil
}
