package fake

import (
	"encoding/json"

	"github.com/berrybytes/01cloud-store/model"
)

type FakeClusterWorkflow struct{}

// DeleteWorkflowByNamespace implements store.ClusterWorkflowInterface
func (*FakeClusterWorkflow) DeleteWorkflowByNamespace(namespace string) error {
	var finalData []model.PublishData
	for _, rdata := range PublishData {
		if rdata.Namespace != namespace {
			finalData = append(finalData, rdata)
		}
	}
	PublishData = finalData
	return nil
}

// DeleteWorkflowLogsByNamespace implements store.ClusterWorkflowInterface
func (*FakeClusterWorkflow) DeleteWorkflowLogsByNamespace(namespace string) error {
	var finalData []model.PodLogsData
	for _, rdata := range PodLogsData {
		if rdata.Namespace != namespace {
			finalData = append(finalData, rdata)
		}
	}
	PodLogsData = finalData
	return nil
}

// GetClusterWorkflowDetail implements store.ClusterWorkflowInterface
func (*FakeClusterWorkflow) GetClusterWorkflowDetail(namespace string, offset int, limit int) ([]*model.ClusterWorkflowMetadata, error) {
	var finalData []*model.ClusterWorkflowMetadata
	var finalPublishData []model.PublishData

	for _, rdata := range PublishData {
		if rdata.Namespace == namespace {
			finalPublishData = append(finalPublishData, rdata)
		}
	}
	jsonbody, err := json.Marshal(finalPublishData)
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(jsonbody, &finalData); err != nil {
		return nil, err
	}
	return finalData, nil
}

// GetCreateClusterWorkflow implements store.ClusterWorkflowInterface
func (*FakeClusterWorkflow) GetCreateClusterWorkflow(name string) (*model.ClusterWorkflowMetadata, error) {
	for _, rdata := range PublishData {
		if rdata.Name == name {
			meta := model.ClusterWorkflowMetadata{}
			jsonbody, err := json.Marshal(rdata)
			if err != nil {
				return nil, err
			}
			if err := json.Unmarshal(jsonbody, &meta); err != nil {
				return nil, err
			}
			return &meta, nil
		}
	}
	return nil, nil
}

// GetCreateClusterWorkflowLog implements store.ClusterWorkflowInterface
func (*FakeClusterWorkflow) GetCreateClusterWorkflowLog(name string) (map[string]interface{}, error) {
	for _, rdata := range PodLogsData {
		if rdata.Name == name {
			mdata, _ := getMap(rdata)
			return mdata, nil

		}
	}
	return nil, nil
}

// StoreWorkflow implements store.ClusterWorkflowInterface
func (*FakeClusterWorkflow) StoreWorkflow(data model.PublishData) {
	PublishData = append(PublishData, data)
}

// UpdateWorkflow implements store.ClusterWorkflowInterface
func (*FakeClusterWorkflow) UpdateWorkflow(data model.PublishData) {
	for index, rdata := range PublishData {
		if rdata.Namespace == data.Namespace {
			PublishData[index] = data
		}
	}
}
