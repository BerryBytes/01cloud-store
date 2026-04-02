package fake

import (
	"github.com/berrybytes/01cloud-store/model"
	corev1 "k8s.io/api/core/v1"
)

type FakeStorage struct{}

// DeleteStorageData implements store.StorageInterface
func (*FakeStorage) DeleteStorageData(namespace string) error {
	var detailsData []PersistanceStorageData
	for _, data := range StorageDataList {
		if data.Namespace != namespace {
			detailsData = append(detailsData, data)
		}
	}
	StorageDataList = detailsData
	return nil
}

// DeleteStorageDataAll implements store.StorageInterface
func (*FakeStorage) DeleteStorageDataAll(namespace string) error {
	var detailsData []PersistanceStorageData
	for _, data := range StorageDataList {
		if data.Namespace != namespace {
			detailsData = append(detailsData, data)
		}
	}
	StorageDataList = detailsData
	return nil
}

// DeleteStorageDataById implements store.StorageInterface
func (*FakeStorage) DeleteStorageDataById(namespace string, id uint) error {
	var detailsData []PersistanceStorageData
	for _, data := range StorageDataList {
		if data.Namespace != namespace {
			detailsData = append(detailsData, data)
		}
	}
	StorageDataList = detailsData
	return nil
}

// GetStorageState implements store.StorageInterface
func (*FakeStorage) GetStorageState(namespace string) ([]map[string]interface{}, error) {
	var detailsData []map[string]interface{}
	for _, data := range StorageDataList {
		if data.Namespace == namespace {
			storageState, _ := getMap(data)
			detailsData = append(detailsData, storageState)
		}
	}
	return detailsData, nil
}

// SetStorageData implements store.StorageInterface
func (*FakeStorage) SetStorageData(namespace string, data *corev1.PersistentVolumeClaimList) {
	detail := PersistanceStorageData{Namespace: namespace, Data: data}
	StorageDataList = append(StorageDataList, detail)

}

// StorageData implements store.StorageInterface
func (*FakeStorage) StorageData(data model.StoragePublish) error {
	StoragePublish = append(StoragePublish, data)
	return nil
}
