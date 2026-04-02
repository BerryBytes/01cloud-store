package fake

import (
	"encoding/json"

	"github.com/berrybytes/01cloud-store/model"
)

type FakeCIWorkflow struct {
}

// DeleteCIPodData implements store.CIWorkflowInterface
func (*FakeCIWorkflow) DeleteCIPodData(namespace string) error {
	var collectedData []model.PodLogsData
	for _, rdata := range PodLogsData {
		if rdata.Namespace != namespace {
			collectedData = append(collectedData, rdata)
		}
	}
	PodLogsData = collectedData
	return nil
}

// DeleteCIWorkflow implements store.CIWorkflowInterface
func (*FakeCIWorkflow) DeleteCIWorkflow(namespace string) error {
	var collectedData []model.PublishDataCi
	for _, rdata := range PublishDataCi {
		if rdata.Namespace != namespace {
			collectedData = append(collectedData, rdata)
		}
	}
	PublishDataCi = collectedData
	return nil
}

// DeleteWorkflow implements store.CIWorkflowInterface
func (*FakeCIWorkflow) DeleteWorkflow(namespace string, workflowId string) error {
	var collectedData []model.PublishDataCi
	for _, rdata := range PublishDataCi {
		if rdata.Namespace != namespace {
			collectedData = append(collectedData, rdata)
		}
	}
	PublishDataCi = collectedData
	return nil
}

// GetBuildImages implements store.CIWorkflowInterface
func (*FakeCIWorkflow) GetBuildImages(namespace string, offset int, limit int) ([]map[string]string, error) {
	images := []map[string]string{}
	for _, rdata := range PublishDataCi {
		if rdata.Namespace == namespace {
			temp := map[string]string{}
			temp["repository_name"] = rdata.CIRequest.RepositoryImage.Name
			temp["repository_tag"] = rdata.CIRequest.RepositoryImage.Tag
			temp["author"] = rdata.CIRequest.Author
			temp["created_at"] = rdata.Workflow.CreationTimestamp.Time.String()
			images = append(images, temp)

		}
	}
	return images, nil
}

// GetLatestWorkflow implements store.CIWorkflowInterface
func (*FakeCIWorkflow) GetLatestWorkflow(namespace string) (*model.WorkflowMetadata, error) {
	len := len(PublishDataCi)
	if len > 0 {
		var response *model.WorkflowMetadata
		databytes, _ := json.Marshal(PublishDataCi[len-1])
		_ = json.Unmarshal(databytes, &response)
		return response, nil
	}
	return nil, nil
}

// GetWorkflow implements store.CIWorkflowInterface
func (*FakeCIWorkflow) GetWorkflow(name string) (map[string]interface{}, error) {
	for _, rdata := range PublishDataCi {
		if rdata.Name == name {
			wf, _ := getMap(rdata)
			return wf, nil
		}

	}
	return map[string]interface{}{}, nil
}

// GetWorkflowCount implements store.CIWorkflowInterface
func (*FakeCIWorkflow) GetWorkflowCount(namespace string, startdate string, enddate string) (int, error) {
	count := len(PublishDataCi)
	return count, nil
}

// GetWorkflowDetail implements store.CIWorkflowInterface
func (*FakeCIWorkflow) GetWorkflowDetail(namespace string, offset int, limit int) ([]*model.WorkflowMetadata, error) {
	var collectedData []*model.PublishDataCi
	for _, rdata := range PublishDataCi {
		if rdata.Namespace == namespace {
			collectedData = append(collectedData, &rdata)
		}
	}
	var response []*model.WorkflowMetadata
	databytes, _ := json.Marshal(collectedData)
	_ = json.Unmarshal(databytes, &response)
	return response, nil
}

// GetWorkflowLog implements store.CIWorkflowInterface
func (*FakeCIWorkflow) GetWorkflowLog(name string) (map[string]interface{}, error) {
	for _, rdata := range PodLogsData {
		if rdata.Name == name {
			wflog, _ := getMap(rdata)
			return wflog, nil
		}

	}
	return map[string]interface{}{}, nil
}

// StorePodData implements store.CIWorkflowInterface
func (*FakeCIWorkflow) StorePodData(data model.PodLogsData) error {
	PodLogsData = append(PodLogsData, data)
	return nil
}

// StoreWorkflow implements store.CIWorkflowInterface
func (*FakeCIWorkflow) StoreWorkflow(data model.PublishDataCi) error {
	PublishDataCi = append(PublishDataCi, data)
	return nil
}

// UpdateWorkflow implements store.CIWorkflowInterface
func (*FakeCIWorkflow) UpdateWorkflow(data model.PublishDataCi) error {
	for index, rdata := range PublishDataCi {
		if data.Namespace == rdata.Namespace {
			PublishDataCi[index] = data
		}
	}
	return nil
}
