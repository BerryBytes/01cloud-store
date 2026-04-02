package firestore

import (
	"encoding/json"
	"fmt"

	"cloud.google.com/go/firestore"
	"github.com/berrybytes/01cloud-store/constant"
	"github.com/berrybytes/01cloud-store/model"
	log "github.com/sirupsen/logrus"
)

type FireReleaseInfo struct {
	client *firestore.Client
}

func NewReleaseInfo() *FireReleaseInfo {
	return &FireReleaseInfo{
		client: FireStoreClient(),
	}
}

func (c *FireReleaseInfo) DeleteReleaseMeta(releaseId string) error {
	cName := fmt.Sprintf("%s-%s", gCloudNS, constant.CollectionReleaseInfo)
	err := DeleteOne(cName, releaseId)
	if err != nil {
		log.Errorf("Store :: %v\n", err)
		return err
	}
	return nil
}

func (c *FireReleaseInfo) StoreRelease(releaseId string, data *model.HelmRelease, valuesString string, cname string) error {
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
	cName := fmt.Sprintf("%s-%s", gCloudNS, constant.CollectionReleaseInfo)
	err = SaveOne(cName, releaseId, k8sreq)
	if err != nil {
		log.Errorf("Store :: %v\n", err)
		return err
	}
	return nil
}

func (c *FireReleaseInfo) GetData(releaseId string) (*model.K8sRelease, error) {
	cName := fmt.Sprintf("%s-%s", gCloudNS, constant.CollectionReleaseInfo)
	data, err := GetOne(cName, releaseId)
	if err != nil {
		return nil, err
	}
	jsonbody, _ := json.Marshal(data)
	meta := model.K8sRelease{}
	if err := json.Unmarshal(jsonbody, &meta); err != nil {
		log.Error("Store :: ", err)
		return nil, err
	}
	return &meta, nil
}

func (c *FireReleaseInfo) StoreRevison(tag string, result *model.HelmRelease) error {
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
	cName := fmt.Sprintf("%s-%s", gCloudNS, constant.CollectionRevisonInfo)
	err := Save(cName, release)
	if err != nil {
		log.Error("Store :: ", err)
		return err
	}
	return nil
}

func (c *FireReleaseInfo) GetRevisonData(namespace string) (*model.RevisionHistory, error) {
	options := model.GetOptions{
		Query: []model.Query{{
			QueryKey:   "namespace",
			QueryValue: namespace,
		}},
	}
	collectionName := fmt.Sprintf("%s-%s", gCloudNS, constant.CollectionRevisonInfo)

	data, err := Get(collectionName, options)
	if err != nil {
		log.Error("Store :: ", err)
		return nil, err
	}
	res := make([]model.Release, 0)
	for _, item := range data {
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

func (c *FireReleaseInfo) DeleteRevison(namespace string) error {
	cName := fmt.Sprintf("%s-%s", gCloudNS, constant.CollectionRevisonInfo)
	err := DeleteAll(cName, namespace)
	if err != nil {
		log.Error("Store :: ", err)
		return err
	}
	return nil
}
