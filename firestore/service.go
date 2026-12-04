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
	if err := c.DeleteServiceData(namespace); err != nil {
		log.Error("Store :: ", err)
	}
	cName := fmt.Sprintf("%s-%s", gCloudNS, constant.CollectionHelmService)
	// ServiceList has no top-level namespace; add one so DeleteServiceData can find it.
	doc, err := ConvertDataToMap(data)
	if err != nil {
		log.Error("Store :: ", err)
		return err
	}
	doc["namespace"] = namespace
	err = Save(cName, doc)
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
