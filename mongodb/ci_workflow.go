package mongodb

import (
	"encoding/json"
	"errors"
	"time"

	"github.com/berrybytes/01cloud-store/constant"
	"github.com/berrybytes/01cloud-store/model"
	"github.com/sirupsen/logrus"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	corev1 "k8s.io/api/core/v1"
)

type MongoCiWorkflow struct {
}

func NewMongoCiWorkflow() *MongoCiWorkflow {
	return &MongoCiWorkflow{}
}

func (c *MongoCiWorkflow) GetWorkflowDetail(namespace string, offset int, limit int) ([]*model.WorkflowMetadata, error) {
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
	data, err := GetFilteredData(constant.CollectionWorkflowInfo, orderData)
	if err != nil {
		return nil, err
	}
	var events []*model.WorkflowMetadata
	for _, item := range data {
		jsonbody, err := json.Marshal(item)
		if err != nil {
			logrus.Error("Store :: ", err)
			continue
		}
		meta := model.WorkflowMetadata{}
		if err := json.Unmarshal(jsonbody, &meta); err != nil {
			logrus.Error("Store :: ", err)
			continue
		}
		meta.CIRequest.ImageRepoPassword = ""
		meta.CIRequest.ImageRepoUsername = ""
		meta.CIRequest.ImageRepoService = ""
		meta.CIRequest.GitAccessToken = ""
		meta.CIRequest.ImageRepoProject = ""
		meta.CIRequest.ConfigPath = ""
		events = append(events, &meta)
	}
	return events, nil
}

func (c *MongoCiWorkflow) GetWorkflowLog(name string) (map[string]interface{}, error) {
	data, err := GetData(constant.CollectionWorkflowLog, name)
	if err != nil {
		return nil, err
	}
	return data, nil

}

func (c *MongoCiWorkflow) GetWorkflow(name string) (map[string]interface{}, error) {
	data, err := GetData(constant.CollectionWorkflowInfo, name)
	if err != nil {
		return nil, err
	}
	return data, nil
}

func (c *MongoCiWorkflow) GetLatestWorkflow(namespace string) (*model.WorkflowMetadata, error) {
	orderData := model.GetOptions{
		SortBy:   -1,
		SortName: "pipeline.completion_time",
		Query: []model.Query{{
			QueryKey:   "namespace",
			QueryValue: namespace,
		}},
		Limit: 1,
		Page:  0,
	}
	data, err := GetFilteredData(constant.CollectionWorkflowInfo, orderData)
	if err != nil {
		return nil, err
	}
	var logs []*model.WorkflowMetadata
	for _, item := range data {
		jsonbody, err := json.Marshal(item)
		if err != nil {
			logrus.Error("Store :: ", err)
			continue
		}
		meta := model.WorkflowMetadata{}
		if err := json.Unmarshal(jsonbody, &meta); err != nil {
			logrus.Error("Store :: ", err)
			continue
		}
		logs = append(logs, &meta)
	}
	if len(logs) > 0 {
		return logs[0], nil
	}
	return nil, errors.New("error fetching next task")
}

func (c *MongoCiWorkflow) GetWorkflowCount(namespace, startdate, enddate string) (int, error) {
	t := time.Now()
	dateend := t
	datestart := time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, time.UTC)
	if startdate != "" {
		datestart, _ = time.Parse("2006-01-02", startdate)
	}
	if enddate != "" {
		dateend, _ = time.Parse("2006-01-02", enddate)
	}
	data, err := GetDataByNamespace(constant.CollectionWorkflowInfo, namespace)
	if err != nil {
		return 0, err
	}
	var events []*model.WorkflowMetadata
	for _, item := range data {
		jsonbody, err := json.Marshal(item)
		if err != nil {
			logrus.Error("Store :: ", err)
			continue
		}
		meta := model.WorkflowMetadata{}
		if err := json.Unmarshal(jsonbody, &meta); err != nil {
			logrus.Error("Store :: ", err)
			continue
		}
		createdDate := meta.Workflow.CreationTimestamp.Time
		if createdDate.After(datestart) && createdDate.Before(dateend) {
			events = append(events, &meta)
		}
	}
	return len(events), nil
}

func (c *MongoCiWorkflow) GetBuildImages(namespace string, offset int, limit int) ([]map[string]string, error) {
	orderData := model.GetOptions{
		SortBy:   -1,
		SortName: "pipeline.creation_time",
		Limit:    int64(limit),
		Page:     int64(offset),
		Query: []model.Query{{
			QueryKey:   "namespace",
			QueryValue: namespace,
		}},
	}
	data, err := GetFilteredData(constant.CollectionWorkflowInfo, orderData)
	if err != nil {
		return nil, err
	}
	images := []map[string]string{}
	for _, item := range data {
		jsonbody, err := json.Marshal(item)
		if err != nil {
			logrus.Error("Store :: ", err)
			continue
		}

		meta := model.WorkflowMetadata{}
		if err := json.Unmarshal(jsonbody, &meta); err != nil {
			logrus.Error("Store :: ", err)
			continue
		}
		v := string(meta.Workflow.Status.Phase)
		if v == "Succeeded" {
			temp := map[string]string{}
			temp["repository_name"] = meta.CIRequest.RepositoryImage.Name
			temp["repository_tag"] = meta.CIRequest.RepositoryImage.Tag
			temp["author"] = meta.CIRequest.Author
			temp["created_at"] = meta.Workflow.CreationTimestamp.String()
			images = append(images, temp)
		}
	}
	return images, nil
}

func (c *MongoCiWorkflow) DeleteWorkflow(namespace string, workflowId string) error {
	err := DeleteManyByFilter(constant.CollectionWorkflowInfo, bson.D{
		{Key: "namespace", Value: namespace},
		{Key: "name", Value: workflowId},
	})
	if err != nil {
		return err
	}
	return nil
}

func (c *MongoCiWorkflow) DeleteCIWorkflow(namespace string) error {
	err := DeleteByNamespace(constant.CollectionWorkflowInfo, namespace)
	if err != nil {
		return err
	}
	return nil
}

func (c *MongoCiWorkflow) DeleteCIPodData(namespace string) error {
	err := DeleteByNamespace(constant.CollectionWorkflowLog, namespace)
	if err != nil {
		return err
	}
	return nil
}

// StoreWorkflow stores the workflow to the firestore
func (controller *MongoCiWorkflow) StoreWorkflow(data model.PublishDataCi) error {
	logrus.Debug("store pipeline :: ", data.Pipeline)
	err := CreateData(constant.CollectionWorkflowInfo, data)
	if err != nil {
		return err
	}
	return nil
}

// UpdateWorkflow updates workflow in the firestore after some changes happens in the workflow object
func (controller *MongoCiWorkflow) UpdateWorkflow(data model.PublishDataCi) error {
	logrus.Debug("update pipeline :: ", data.Pipeline)
	err := UpdateData(constant.CollectionWorkflowInfo, data, data.Name)
	if err != nil {
		return err
	}
	return nil
}

// StorePodData stores the logs of every pod which are used in building the job
func (controller *MongoCiWorkflow) StorePodData(data model.PodLogsData) error {
	if data.Log.Log == "" {
		return nil
	}
	doc, err := GetData(constant.CollectionWorkflowLog, data.Name)
	if err == nil {
		logrus.Debug("Store :: updating record to workflow log")
		doc["logs"] = append(doc["logs"].(primitive.A), map[string]interface{}{
			"log":  data.Log.Log,
			"step": data.Log.Step,
			"type": data.Log.Type,
		})
		err = UpdateData(constant.CollectionWorkflowLog, doc, data.Name)
		return err

	} else {
		logrus.Debug("Store :: Adding New record to workflow log")
		out := map[string]interface{}{
			"namespace": data.Namespace,
			"name":      data.Name,
			"type":      data.Type,
			"logs": []interface{}{map[string]interface{}{
				"log":  data.Log.Log,
				"step": data.Log.Step,
				"type": data.Log.Type,
			}},
		}
		err = CreateData(constant.CollectionWorkflowLog, out)
		return err
	}
}

// StoreEventData stores the event data to Firestore
// ie. Build success event or Failure envent etc.
func (controller *MongoCiWorkflow) StoreEventData(data *corev1.Event) error {
	err := CreateData(constant.CollectionEventLog, data)
	if err != nil {
		return err
	}
	return nil

}
