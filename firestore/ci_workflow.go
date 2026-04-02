package firestore

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/berrybytes/01cloud-store/constant"
	"github.com/berrybytes/01cloud-store/model"
	log "github.com/sirupsen/logrus"
	corev1 "k8s.io/api/core/v1"

	"cloud.google.com/go/firestore"
)

type FireCIWorkflow struct {
	client *firestore.Client
}

func NewCIWorkflow() *FireCIWorkflow {
	return &FireCIWorkflow{
		client: FireStoreClient(),
	}
}

func (c *FireCIWorkflow) GetWorkflowDetail(namespace string, offset int, limit int) ([]*model.WorkflowMetadata, error) {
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
	cName := fmt.Sprintf("%s-%s", gCloudNS, constant.CollectionWorkflowInfo)
	data, err := Get(cName, options)
	if err != nil {
		log.Error("Store :: ", err)
		return nil, err
	}
	var events []*model.WorkflowMetadata

	for _, item := range data {
		jsonbody, err := json.Marshal(item)
		if err != nil {
			log.Error("Store :: ", err)
			continue
		}
		meta := model.WorkflowMetadata{}
		if err := json.Unmarshal(jsonbody, &meta); err != nil {
			log.Error("Store :: ", err)
			continue
		}
		// meta.CIRequest.ImageRepoPassword = ""
		// meta.CIRequest.ImageRepoUsername = ""
		// meta.CIRequest.ImageRepoService = ""
		// meta.CIRequest.ArgoServerUrl = ""
		// meta.CIRequest.GitAccessToken = ""
		// meta.CIRequest.ImageRepoProject = ""
		// meta.CIRequest.ConfigPath = ""
		events = append(events, &meta)
	}
	return events, nil
}

func (c *FireCIWorkflow) GetWorkflowLog(name string) (map[string]interface{}, error) {
	cName := fmt.Sprintf("%s-%s", gCloudNS, constant.CollectionWorkflowLog)
	data, err := GetOne(cName, name)
	if err != nil {
		return nil, err
	}
	return data, nil
}

func (c *FireCIWorkflow) GetWorkflow(name string) (map[string]interface{}, error) {
	cName := fmt.Sprintf("%s-%s", gCloudNS, constant.CollectionWorkflowInfo)
	data, err := GetOne(cName, name)
	if err != nil {
		return nil, err
	}
	return data, nil
}

func (c *FireCIWorkflow) GetLatestWorkflow(namespace string) (*model.WorkflowMetadata, error) {
	options := model.GetOptions{
		SortBy:   -1,
		SortName: "pipeline.completion_time",
		Query: []model.Query{{
			QueryKey:   "namespace",
			QueryValue: namespace,
		}},
	}
	cName := fmt.Sprintf("%s-%s", gCloudNS, constant.CollectionWorkflowInfo)
	data, err := Get(cName, options)
	if err != nil {
		log.Error("Store :: ", err)
		return nil, err
	}
	var logs []*model.WorkflowMetadata
	for _, item := range data {
		jsonbody, err := json.Marshal(item)
		if err != nil {
			log.Error("Store :: ", err)
			continue
		}
		meta := model.WorkflowMetadata{}
		if err := json.Unmarshal(jsonbody, &meta); err != nil {
			log.Error("Store :: ", err)
			continue
		}
		logs = append(logs, &meta)
	}
	if len(logs) > 0 {
		return logs[0], nil
	}
	return nil, errors.New("error fetching next task")
}

func (c *FireCIWorkflow) GetWorkflowCount(namespace, startdate, enddate string) (int, error) {
	t := time.Now()
	dateend := t
	datestart := time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, time.UTC)
	if startdate != "" {
		datestart, _ = time.Parse("2006-01-02", startdate)
	}
	if enddate != "" {
		dateend, _ = time.Parse("2006-01-02", enddate)
	}
	options := model.GetOptions{
		Query: []model.Query{{
			QueryKey:   "namespace",
			QueryValue: namespace,
		}},
	}
	cName := fmt.Sprintf("%s-%s", gCloudNS, constant.CollectionWorkflowInfo)
	data, err := Get(cName, options)
	if err != nil {
		log.Error("Store :: ", err)
		return 0, err
	}
	var events []*model.WorkflowMetadata
	for _, item := range data {
		jsonbody, err := json.Marshal(item)
		if err != nil {
			log.Error("Store :: ", err)
			continue
		}

		meta := model.WorkflowMetadata{}
		if err := json.Unmarshal(jsonbody, &meta); err != nil {
			log.Error("Store :: ", err)
			continue
		}
		createdDate := meta.Workflow.CreationTimestamp.Time
		if createdDate.After(datestart) && createdDate.Before(dateend) {
			events = append(events, &meta)
		}
		return len(events), nil

	}
	return len(events), nil
}

func (c *FireCIWorkflow) GetBuildImages(namespace string, offset int, limit int) ([]map[string]string, error) {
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
	cName := fmt.Sprintf("%s-%s", gCloudNS, constant.CollectionWorkflowInfo)
	data, err := Get(cName, options)
	if err != nil {
		log.Error("Store :: ", err)
		return nil, err
	}
	images := []map[string]string{}

	for _, item := range data {
		jsonbody, err := json.Marshal(item)
		if err != nil {
			log.Error("Store :: ", err)
			continue
		}

		meta := model.WorkflowMetadata{}
		if err := json.Unmarshal(jsonbody, &meta); err != nil {
			log.Error("Store :: ", err)
			continue
		}
		v := string(meta.Workflow.Status.Phase)
		if v == "Succeeded" {
			temp := map[string]string{}
			temp["repository_name"] = meta.CIRequest.RepositoryImage.Name
			temp["repository_tag"] = meta.CIRequest.RepositoryImage.Tag
			temp["author"] = meta.CIRequest.Author
			temp["created_at"] = meta.Workflow.CreationTimestamp.Time.String()
			images = append(images, temp)
		}
	}
	return images, nil
}

func (c *FireCIWorkflow) DeleteWorkflow(namespace string, workflowId string) error {
	cName := fmt.Sprintf("%s-%s", gCloudNS, "workflow-info")
	err := DeleteOne(cName, workflowId)
	if err != nil {
		return err
	}
	return nil
}

func (c *FireCIWorkflow) DeleteCIWorkflow(namespace string) error {
	cName := fmt.Sprintf("%s-%s", gCloudNS, constant.CollectionWorkflowInfo)
	err := DeleteAll(cName, namespace)
	if err != nil {
		log.Error("Store :: ", err)
		return err
	}
	return nil
}

func (c *FireCIWorkflow) DeleteCIPodData(namespace string) error {
	cName := fmt.Sprintf("%s-%s", gCloudNS, constant.CollectionWorkflowLog)
	err := DeleteAll(cName, namespace)
	if err != nil {
		log.Error("Store :: ", err)
		return err
	}
	return nil
}

// StoreWorkflow stores the workflow to the firestore
func (controller *FireCIWorkflow) StoreWorkflow(data model.PublishDataCi) error {
	cName := fmt.Sprintf("%s-%s", gCloudNS, constant.CollectionWorkflowInfo)
	err := SaveOne(cName, data.Name, data)
	if err != nil {
		log.Error("Store :: ", err)
		return err
	}
	return nil
}

// UpdateWorkflow updates workflow in the firestore after some changes happens in the workflow object
func (controller *FireCIWorkflow) UpdateWorkflow(data model.PublishDataCi) error {
	cName := fmt.Sprintf("%s-%s", gCloudNS, constant.CollectionWorkflowInfo)
	err := Update(cName, data.Name, data)
	if err != nil {
		log.Error("Store :: ", err)
		return err
	}
	return nil
}

// StorePodData stores the logs of every pod which are used in building the job
func (controller *FireCIWorkflow) StorePodData(data model.PodLogsData) error {
	if data.Log.Log == "" {
		return nil
	}
	cName := fmt.Sprintf("%s-%s", gCloudNS, constant.CollectionWorkflowLog)
	response, err := GetOne(cName, data.Name)
	if err == nil && response != nil {
		log.Debug("Store :: updating record to workflow log")
		out := map[string]interface{}{
			"logs": append(response["logs"].([]interface{}), map[string]interface{}{
				"log":  data.Log.Log,
				"step": data.Log.LogSteps.Step,
				"type": data.Log.LogSteps.Type,
			}),
		}
		err := Update(cName, data.Name, out)
		if err != nil {
			return err
		}
	} else {
		log.Debug("Store :: Adding New record to workflow log")
		out := map[string]interface{}{
			"namespace": data.Namespace,
			"name":      data.Name,
			"logs": []interface{}{map[string]interface{}{
				"log":  data.Log.Log,
				"step": data.Log.LogSteps.Step,
				"type": data.Log.LogSteps.Type,
			}},
		}
		err := Update(cName, data.Name, out)
		if err != nil {
			return err
		}
	}
	return nil

}

// StoreEventData stores the event data to Firestore
// ie. Build success event or Failure envent etc.
func (controller *FireCIWorkflow) StoreEventData(data *corev1.Event) error {
	cName := fmt.Sprintf("%s-%s", gCloudNS, constant.CollectionEventLog)
	err := Save(cName, data)
	if err != nil {
		log.Error("Store :: ", err)
	}
	return err
}
