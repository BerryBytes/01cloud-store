package mongodb

import (
	"encoding/json"
	"fmt"

	"github.com/berrybytes/01cloud-store/constant"
	"github.com/berrybytes/01cloud-store/model"
	log "github.com/sirupsen/logrus"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type MongoReleaseInfo struct{}

func NewMongoReleaseInfo() *MongoReleaseInfo {
	return &MongoReleaseInfo{}
}

func (c *MongoReleaseInfo) GetData(releaseId string) (*model.K8sRelease, error) {
	// CreateData always inserts; take the newest version stored for this release.
	dsnap, err := GetOneByFilter(constant.CollectionReleaseInfo,
		bson.D{{Key: "release_id", Value: releaseId}},
		options.FindOne().SetSort(bson.D{{Key: "version", Value: -1}}))
	if err != nil {
		return nil, err
	}
	jsonbody, _ := json.Marshal(dsnap)
	meta := model.K8sRelease{}
	if err := json.Unmarshal(jsonbody, &meta); err != nil {
		log.Error("Store :: ", err)
		return nil, err
	}
	return &meta, nil

}

func (c *MongoReleaseInfo) GetRevisonData(releaseId string) (*model.RevisionHistory, error) {
	dsnap, err := GetDataByNamespace(constant.CollectionRevisonInfo, releaseId)
	if err != nil {
		return nil, err
	}
	res := make([]model.Release, 0)
	for _, item := range dsnap {
		jsonbody, _ := json.Marshal(item)
		meta := model.Release{}
		if err := json.Unmarshal(jsonbody, &meta); err != nil {
			log.Error("Store :: ", err)
			continue
		}
		res = append(res, meta)
	}
	return &model.RevisionHistory{Release: res}, nil

}

func (c *MongoReleaseInfo) DeleteReleaseMeta(releaseId string) error {
	err := DeleteManyByFilter(constant.CollectionReleaseInfo, bson.D{{Key: "release_id", Value: releaseId}})
	if err != nil {
		log.Errorf("Store :: %v\n", err)
		return err
	}
	return nil
}

func (c *MongoReleaseInfo) StoreRelease(releaseId string, data *model.HelmRelease, valuesString string, cname string) error {
	jsonString, _ := json.Marshal(data.Config)
	dataInfo := &model.Info{}
	dataByte, _ := json.Marshal(data.Info)
	err := json.Unmarshal(dataByte, dataInfo)
	if err != nil {
		log.Error("Store :: ", err)
		return err
	}
	k8sreq := &model.K8sRelease{
		Name:         data.Name,
		Namespace:    data.Namespace,
		ReleaseId:    releaseId,
		Version:      data.Version,
		Manifest:     data.Manifest,
		Info:         dataInfo,
		Config:       string(jsonString),
		CName:        cname,
		ValuesString: valuesString,
	}
	err = CreateData(constant.CollectionReleaseInfo, k8sreq)
	if err != nil {
		log.Errorf("Store %v\n", err)
		return err
	}
	return nil
}

func (c *MongoReleaseInfo) StoreRevison(tag string, result *model.HelmRelease) error {
	release := &model.Release{
		Name:          result.Name,
		Namespace:     result.Namespace,
		Description:   result.Info.Description,
		Status:        string(result.Info.Status),
		Version:       result.Version,
		Tag:           tag,
		FirstDeployed: result.Info.FirstDeployed,
		LastDeployed:  result.Info.LastDeployed,
	}
	err := CreateData(fmt.Sprintf(constant.CollectionRevisonInfo), release)
	if err != nil {
		log.Error("Store :: ", err)
		return err
	}
	return nil
}

func (c *MongoReleaseInfo) DeleteRevison(namespace string) error {
	err := DeleteByNamespace(constant.CollectionRevisonInfo, namespace)
	if err != nil {
		return err
	}
	return nil
}
