package mongodb

import (
	"encoding/json"

	"github.com/berrybytes/01cloud-store/constant"
	"github.com/berrybytes/01cloud-store/model"
	log "github.com/sirupsen/logrus"
)

type MongoClusterWorkflow struct {
}

func NewMongoClusterWorkflow() *MongoClusterWorkflow {
	return &MongoClusterWorkflow{}
}

func (c *MongoClusterWorkflow) GetCreateClusterWorkflow(name string) (*model.ClusterWorkflowMetadata, error) {
	workflow, err := GetData(constant.CollectionClusterInfo, name)
	if err != nil {
		return nil, err
	}
	jsonbody, err := json.Marshal(workflow)
	if err != nil {
		log.Error("Store :: ", err)
		return nil, err
	}
	log.Debug("Store :: cluster workflow", jsonbody)
	meta := model.ClusterWorkflowMetadata{}
	if err := json.Unmarshal(jsonbody, &meta); err != nil {
		log.Error("Store :: ", err)
		return nil, err
	}
	return &meta, nil

}

func (c *MongoClusterWorkflow) GetClusterWorkflowDetail(namespace string, offset int, limit int) ([]*model.ClusterWorkflowMetadata, error) {
	orderData := model.GetOptions{
		SortBy:   -1,
		SortName: "pipeline.creation_time",
		Page:     int64(offset),
		Limit:    int64(limit),
		Query: []model.Query{{
			QueryKey:   "namespace",
			QueryValue: namespace,
		}},
	}
	workflowDetail, err := GetFilteredData(constant.CollectionClusterInfo, orderData)
	if err != nil {
		return nil, err
	}
	var events []*model.ClusterWorkflowMetadata
	for _, doc := range workflowDetail {
		jsonbody, err := json.Marshal(doc)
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

func (c *MongoClusterWorkflow) GetCreateClusterWorkflowLog(name string) (map[string]interface{}, error) {
	workflowLog, err := GetData(constant.CollectionClusterLog, name)
	if err != nil {
		return nil, err
	}
	return workflowLog, nil
}

func (controller *MongoClusterWorkflow) StoreWorkflow(data model.PublishData) {
	err := CreateData(constant.CollectionClusterInfo, data)
	if err != nil {
		log.Fatal(err)
	}
}

// UpdateWorkflow updates create-cluster in the firestore after some changes happens in the create-cluster object
func (controller *MongoClusterWorkflow) UpdateWorkflow(data model.PublishData) {
	err := UpdateData(constant.CollectionClusterInfo, data, data.Name)
	if err != nil {
		log.Fatal(err)
	}
}

func (controller *MongoClusterWorkflow) DeleteWorkflowByNamespace(namespace string) error {
	err := DeleteByNamespace(constant.CollectionClusterInfo, namespace)
	if err != nil {
		return err
	}
	return nil
}

func (controller *MongoClusterWorkflow) DeleteWorkflowLogsByNamespace(namespace string) error {
	err := DeleteByNamespace(constant.CollectionClusterLog, namespace)
	if err != nil {
		return err
	}
	return nil
}
