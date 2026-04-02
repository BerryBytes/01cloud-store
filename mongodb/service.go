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
	err := CreateData(constant.CollectionHelmService, data)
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
