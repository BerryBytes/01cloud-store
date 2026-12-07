package firestore

import (
	"encoding/json"
	"fmt"

	"cloud.google.com/go/firestore"
	"github.com/berrybytes/01cloud-store/constant"
	"github.com/berrybytes/01cloud-store/model"
	log "github.com/sirupsen/logrus"
)

type FireCImetric struct {
	client *firestore.Client
}

func NewCImetric() *FireCImetric {
	return &FireCImetric{
		client: FireStoreClient(),
	}
}

func (c *FireCImetric) GetCiMetrics(namespace string) (map[string]interface{}, error) {
	cName := fmt.Sprintf("%s-%s", gCloudNS, constant.CollectionCiMetrics)
	data, err := GetOne(cName, namespace)
	if err != nil {
		return nil, err
	}
	return data, nil
}

// UpdateMetrics updates the ci build job metrics to firestore
// ie. success count , Failure count etc.
func (controller *FireCImetric) UpdateMetrics(namespace string, metric string) error {
	cName := fmt.Sprintf("%s-%s", gCloudNS, constant.CollectionCiMetrics)
	data, err := GetOne(cName, namespace)
	d := model.CIMetrics{Name: namespace}
	if err == nil && data != nil {
		log.Debug("Store :: Updating Record to metrics")
		jsonData, err := json.Marshal(data)
		if err != nil {
			return err
		}
		err = json.Unmarshal(jsonData, &d)
		if err != nil {
			return err
		}
	} else {
		err = SaveOne(cName, namespace, d)
		if err != nil {
			return err
		}
	}
	// While Aborted build job will receive NotBuild also in same time so to make that correct
	// we have subtracted one from not build. we checked >=0 for preventing negative count at 1'st Abort condition
	switch metric {
	case constant.Aborted:
		if d.NotBuild >= 0 {
			d.NotBuild--
		}
		d.Aborted++
	case constant.Success:
		d.Success++
	case constant.NotBuild:
		d.NotBuild++
		if d.NotBuild < 0 {
			d.NotBuild = 0
		}
	case constant.Unstable:
		d.Unstable++
	}
	err = Update(cName, namespace, d)
	if err != nil {
		return err
	}
	return nil
}

func (controller *FireCImetric) DeleteMetrics(namespace string) error {
	cName := fmt.Sprintf("%s-%s", gCloudNS, constant.CollectionCiMetrics)
	err := DeleteDoc(cName, namespace)
	if err != nil {
		log.Error("Store :: ", err)
		return err
	}
	return nil
}
