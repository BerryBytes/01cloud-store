package firestore

import (
	"encoding/json"
	"fmt"

	"cloud.google.com/go/firestore"
	"github.com/berrybytes/01cloud-store/constant"
	"github.com/berrybytes/01cloud-store/model"
	log "github.com/sirupsen/logrus"
)

type FireClusterWorkflow struct {
	client *firestore.Client
}

func NewClusterWorkflow() *FireClusterWorkflow {
	return &FireClusterWorkflow{
		client: FireStoreClient(),
	}
}

func (c *FireClusterWorkflow) GetCreateClusterWorkflow(name string) (*model.ClusterWorkflowMetadata, error) {
	cName := fmt.Sprintf("%s-%s", gCloudNS, constant.CollectionClusterInfo)
	data, err := GetOne(cName, name)
	if err != nil {
		return nil, err
	}
	meta := model.ClusterWorkflowMetadata{}
	jsonbody, err := json.Marshal(data)
	if err != nil {
		log.Error("Store :: ", err)
		return nil, err
	}
	if err := json.Unmarshal(jsonbody, &meta); err != nil {
		log.Error("Store :: ", err)
		return nil, err
	}
	return &meta, nil
}

func (c *FireClusterWorkflow) GetClusterWorkflowDetail(namespace string, offset int, limit int) ([]*model.ClusterWorkflowMetadata, error) {
	options := model.GetOptions{
		SortBy:   -1,
		SortName: "pipeline.creation_time",
		Limit:    int64(limit),
		Page:     int64(offset),
		Query: []model.Query{{
			QueryKey:   "namespace",
			QueryValue: namespace,
		}},
	}
	cName := fmt.Sprintf("%s-%s", gCloudNS, constant.CollectionClusterInfo)
	data, err := Get(cName, options)
	if err != nil {
		log.Error("Store :: ", err)
		return nil, err
	}
	var events []*model.ClusterWorkflowMetadata

	for _, item := range data {
		jsonbody, err := json.Marshal(item)
		if err != nil {
			log.Error("Store :: ", err)
			continue
		}

		meta := model.ClusterWorkflowMetadata{}
		if err := json.Unmarshal(jsonbody, &meta); err != nil {
			log.Error("Store :: ", err)
			continue
		}
		meta.CIRequest.ImageRepoPassword = ""
		meta.CIRequest.ImageRepoUsername = ""
		meta.CIRequest.ImageRepoService = ""
		meta.CIRequest.UserAccessKey = ""
		meta.CIRequest.UserSecretKey = ""
		meta.CIRequest.BucketAccessKey = ""
		meta.CIRequest.BucketSecretKey = ""
		meta.CIRequest.ImageRepoProject = ""
		meta.CIRequest.ConfigPath = ""
		events = append(events, &meta)
	}
	return events, nil
}

func (c *FireClusterWorkflow) GetCreateClusterWorkflowLog(name string) (map[string]interface{}, error) {
	cName := fmt.Sprintf("%s-%s", gCloudNS, constant.CollectionClusterLog)
	data, err := GetOne(cName, name)
	if err != nil {
		return nil, err
	}
	return data, nil
}

func (controller *FireClusterWorkflow) StoreWorkflow(data model.PublishData) {
	cName := fmt.Sprintf("%s-%s", gCloudNS, constant.CollectionClusterInfo)
	err := SaveOne(cName, data.Name, data)
	if err != nil {
		log.Error("Store :: ", err)
	}
}

// UpdateWorkflow updates create-cluster in the firestore after some changes happens in the create-cluster object
func (controller *FireClusterWorkflow) UpdateWorkflow(data model.PublishData) {
	cName := fmt.Sprintf("%s-%s", gCloudNS, constant.CollectionClusterInfo)
	err := Update(cName, data.Name, data)
	if err != nil {
		log.Error("Store :: ", err)
	}
}

func (controller *FireClusterWorkflow) DeleteWorkflowByNamespace(namespace string) error {
	cName := fmt.Sprintf("%s-%s", gCloudNS, constant.CollectionClusterInfo)
	err := DeleteAll(cName, namespace)
	if err != nil {
		log.Error("Store :: ", err)
		return err
	}
	return nil
}

func (controller *FireClusterWorkflow) DeleteWorkflowLogsByNamespace(namespace string) error {
	cName := fmt.Sprintf("%s-%s", gCloudNS, constant.CollectionClusterLog)
	err := DeleteAll(cName, namespace)
	if err != nil {
		log.Error("Store :: ", err)
		return err
	}
	return nil
}
