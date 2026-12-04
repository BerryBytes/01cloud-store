package mongodb

import (
	"github.com/berrybytes/01cloud-store/constant"
	corev1 "k8s.io/api/core/v1"
)

type MongoService struct{}

func NewService() *MongoService {
	return &MongoService{}
}

func (c *MongoService) StoreServiceData(data *corev1.ServiceList, namespace string) error {
	// Replace the namespace's previous snapshot, as the firestore store does.
	if err := c.DeleteServiceData(namespace); err != nil {
		return err
	}
	// ServiceList has no top-level namespace; add one so DeleteServiceData can find it.
	doc, err := toMap(data)
	if err != nil {
		return err
	}
	doc["namespace"] = namespace
	err = CreateData(constant.CollectionHelmService, doc)
	if err != nil {
		return err
	}
	return nil
}

func (c *MongoService) DeleteServiceData(namespace string) error {
	err := DeleteByNamespace(constant.CollectionHelmService, namespace)
	if err != nil {
		return err
	}
	return nil
}
