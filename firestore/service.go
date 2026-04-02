package firestore

import (
	"fmt"

	"cloud.google.com/go/firestore"
	"github.com/berrybytes/01cloud-store/constant"
	log "github.com/sirupsen/logrus"
	corev1 "k8s.io/api/core/v1"
)

type FireService struct {
	client *firestore.Client
}

func NewService() *FireService {
	return &FireService{
		client: FireStoreClient(),
	}
}

func (c *FireService) StoreServiceData(data *corev1.ServiceList, namespace string) error {
	c.DeleteServiceData(namespace)
	cName := fmt.Sprintf("%s-%s", gCloudNS, constant.CollectionHelmService)
	err := Save(cName, data)
	if err != nil {
		log.Error("Store :: ", err)
		return err
	}
	return nil
}

func (c *FireService) DeleteServiceData(namespace string) error {
	cName := fmt.Sprintf("%s-%s", gCloudNS, constant.CollectionHelmService)
	err := DeleteAll(cName, namespace)
	if err != nil {
		log.Error("Store :: ", err)
		return nil
	}
	return nil
}
