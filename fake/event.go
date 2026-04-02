package fake

import (
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

type FakeEvent struct{}

// DeleteEventData implements store.EventInterface
func (*FakeEvent) DeleteEventData(namespace string) error {
	var updatedData []*corev1.Event
	for _, data := range ActivityLog {
		if data.Namespace != namespace {
			updatedData = append(updatedData, data)
		}
	}
	ActivityLog = updatedData
	return nil
}

// StoreEventData implements store.EventInterface
func (*FakeEvent) StoreEventData(data *corev1.Event) error {
	ActivityLog = append(ActivityLog, data)
	return nil
}

// StoreEventError implements store.EventInterface
func (*FakeEvent) StoreEventError(data *metav1.Status) error {
	EventStatus = append(EventStatus, data)
	return nil
}
