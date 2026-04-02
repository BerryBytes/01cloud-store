package mongodb

import (
	"github.com/berrybytes/01cloud-store/constant"
	"github.com/berrybytes/01cloud-store/model"
	log "github.com/sirupsen/logrus"
	corev1 "k8s.io/api/core/v1"
)

type MongoStorage struct{}

func NewStorage() *MongoStorage {
	return &MongoStorage{}
}

// DeleteStorageData implements store.StorageInterface
func (c *MongoStorage) DeleteStorageData(namespace string) error {
	err := DeleteByNamespace(constant.CollectionStorageInfo, namespace)
	if err != nil {
		return err
	}
	return nil
}

// DeleteStorageDataAll implements store.StorageInterface
func (c *MongoStorage) DeleteStorageDataAll(namespace string) error {
	err := DeleteByNamespace(constant.CollectionStorageInfo, namespace)
	if err != nil {
		return err
	}
	return nil
}

// DeleteStorageDataById implements store.StorageInterface
func (c *MongoStorage) DeleteStorageDataById(namespace string, id uint) error {
	err := DeleteData(constant.CollectionStorageInfo, namespace)
	if err != nil {
		return err
	}
	return nil
}

// GetStorageState implements store.StorageInterface
func (c *MongoStorage) GetStorageState(namespace string) ([]map[string]interface{}, error) {
	datas, err := GetDataByNamespace(constant.CollectionStorageInfo, namespace)
	if err != nil {
		log.Error("Store :: ", err)
		return nil, err
	}
	return datas, nil
}

// SetStorageData implements store.StorageInterface
func (c *MongoStorage) SetStorageData(namespace string, data *corev1.PersistentVolumeClaimList) {
	c.DeleteStorageData(namespace)
	js := struct {
		Namespace string
		Data      *corev1.PersistentVolumeClaimList
	}{
		Namespace: namespace,
		Data:      data,
	}
	err := CreateData(constant.CollectionStorageInfo, js)
	if err != nil {
		log.Error("Store :: ", err)
	}
}

// StorageData implements store.StorageInterface
func (c *MongoStorage) StorageData(data model.StoragePublish) error {
	err := CreateData(constant.CollectionStorageInfo, data)
	if err != nil {
		return err
	}
	return nil
}
