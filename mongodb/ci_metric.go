package mongodb

import (
	"encoding/json"

	"github.com/berrybytes/01cloud-store/constant"
	"github.com/berrybytes/01cloud-store/model"
	log "github.com/sirupsen/logrus"
	"go.mongodb.org/mongo-driver/bson"
)

type MongoCImetric struct {
}

func NewCImetric() *MongoCImetric {
	return &MongoCImetric{}
}

func (c *MongoCImetric) GetCiMetrics(namespace string) (map[string]interface{}, error) {
	data, err := GetData(constant.CollectionCiMetrics, namespace)
	if err != nil {
		log.Error("Store :: ", err)
		return nil, err
	}
	return data, nil
}

// UpdateMetrics updates the ci build job metrics to firestore
// ie. success count , Failure count etc.
func (controller *MongoCImetric) UpdateMetrics(name string, metric string) error {
	doc, err := GetData(constant.CollectionCiMetrics, name)
	d := model.CIMetrics{
		Name: name,
	}
	if err == nil && doc != nil {
		log.Debug("Store :: Updating Record to metrics")
		jsonData, err := json.Marshal(doc)
		if err != nil {
			return err
		}
		err = json.Unmarshal(jsonData, &d)
		if err != nil {
			return err
		}
	} else {
		err = CreateData(constant.CollectionCiMetrics, d)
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
	return UpdateData(constant.CollectionCiMetrics, d, name)
}

func (controller *MongoCImetric) DeleteMetrics(namespace string) error {
	// Metrics documents are keyed by name (== namespace); they have no namespace field.
	return DeleteManyByFilter(constant.CollectionCiMetrics, bson.D{{Key: "name", Value: namespace}})
}
