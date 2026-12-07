package firestore

import (
	"fmt"
	"os"

	"cloud.google.com/go/firestore"
	"github.com/berrybytes/01cloud-store/constant"
	"github.com/berrybytes/01cloud-store/model"
	log "github.com/sirupsen/logrus"
	corev1 "k8s.io/api/core/v1"
)

type FireStorage struct {
	client *firestore.Client
}

func NewStorage() *FireStorage {
	return &FireStorage{
		client: FireStoreClient(),
	}
}

func (c *FireStorage) GetStorageState(namespace string) ([]map[string]interface{}, error) {
	options := model.GetOptions{
		Query: []model.Query{{
			QueryKey:   "namespace",
			QueryValue: namespace,
		}}}
	collectionName := fmt.Sprintf("%s-%s", gCloudNS, constant.CollectionStorageInfo)

	data, err := Get(collectionName, options)
	if err != nil {
		log.Error("Store :: ", err)
		return nil, err
	}
	return data, nil
}

func (c *FireStorage) SetStorageData(namespace string, data *corev1.PersistentVolumeClaimList) {
	if err := c.DeleteStorageData(namespace); err != nil {
		log.Error("Store :: ", err)
	}
	// Write "namespace" (queried by GetStorageState/DeleteAll) and keep the
	// legacy "Namespace" and "Data" keys for existing readers.
	js := map[string]interface{}{
		"namespace": namespace,
		"Namespace": namespace,
		"Data":      data,
	}
	cName := fmt.Sprintf("%s-%s", gCloudNS, constant.CollectionStorageInfo)
	err := Save(cName, js)
	if err != nil {
		log.Error("Store :: ", err)
	}
}

func (c *FireStorage) StorageData(data model.StoragePublish) error {
	cName := fmt.Sprintf("%s-%s", os.Getenv("GCLOUD_NAMESPACE"), constant.CollectionStorageInfo)
	dName := fmt.Sprintf("%s-%d", data.Namespace, data.ID)
	err := SaveOne(cName, dName, data)
	if err != nil {
		log.Error("Store :: ", err)
		return err
	}
	return nil
}

func (c *FireStorage) DeleteStorageDataById(namespace string, id uint) error {
	cName := fmt.Sprintf("%s-%s", os.Getenv("GCLOUD_NAMESPACE"), constant.CollectionStorageInfo)
	dName := fmt.Sprintf("%s-%d", namespace, id)
	err := DeleteOne(cName, dName)
	if err != nil {
		log.Errorf("Store ::  %v", err)
		return err
	}
	return nil
}

func (c *FireStorage) DeleteStorageData(namespace string) error {
	cName := fmt.Sprintf("%s-%s", gCloudNS, constant.CollectionStorageInfo)
	err := DeleteAll(cName, namespace)
	if err != nil {
		log.Error("Store :: ", err)
		return err
	}
	return nil
}

func (c *FireStorage) DeleteStorageDataAll(namespace string) error {
	cName := fmt.Sprintf("%s-%s", gCloudNS, constant.CollectionStorageInfo)
	err := DeleteAll(cName, namespace)
	if err != nil {
		log.Errorf("err %v", err)
		return err
	}
	return nil
}
