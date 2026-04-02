package store

import (
	firestore "github.com/berrybytes/01cloud-store/firestore"
	"github.com/berrybytes/01cloud-store/mongodb"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

type EventCollectionInterface interface {
	Event() EventInterface
}

func (c *Store) Event() EventInterface {
	if c.isFirestore() {
		return firestore.NewEvent()
	}
	if isMongo() {
		return mongodb.NewEvent()
	}
	return nil
}

type EventInterface interface {
	StoreEventError(data *metav1.Status) error
	StoreEventData(data *corev1.Event) error
	DeleteEventData(namespace string) error
}
