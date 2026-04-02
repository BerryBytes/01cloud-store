package fake

import (
	"encoding/json"

	"github.com/berrybytes/01cloud-store/model"
)

type FakePodState struct{}

// DeletePodData implements store.PodStateInterface
func (*FakePodState) DeletePodData(namespace string) error {
	var updatedData []*model.PodEvent
	for _, data := range PodEvent {
		if data.Namespace != namespace {
			updatedData = append(updatedData, data)
		}
	}
	PodEvent = updatedData
	return nil
}

// DeletePodState implements store.PodStateInterface
func (*FakePodState) DeletePodState(namespace string) []map[string]interface{} {
	var updatedData []*model.PodEvent
	for _, data := range PodEvent {
		if data.Namespace != namespace {
			updatedData = append(updatedData, data)
		}
	}
	PodEvent = updatedData
	var returnedData []map[string]interface{}
	dataBytes, err := json.Marshal(updatedData)
	if err != nil {
		return nil
	}
	err = json.Unmarshal(dataBytes, &returnedData)
	if err != nil {
		return nil
	}
	return returnedData
}

// GetAddOnState implements store.PodStateInterface
func (*FakePodState) GetAddOnState(namespace string) ([]map[string]interface{}, error) {
	var updatedData []map[string]interface{}
	for _, data := range PodEvent {
		if data.Namespace == namespace {
			addOn, _ := getMap(data)
			updatedData = append(updatedData, addOn)
		}
	}
	return updatedData, nil
}

// GetEnvironmentState implements store.PodStateInterface
func (*FakePodState) GetEnvironmentState(namespace string) ([]map[string]interface{}, string, bool, error) {
	var updatedData []map[string]interface{}
	for _, data := range EnvironmentState {
		if data.Namespace == namespace {
			envState, _ := getMap(data)
			updatedData = append(updatedData, envState)
		}
	}
	return updatedData, "Pending", false, nil
}

// GetPodStatus implements store.PodStateInterface
func (*FakePodState) GetPodStatus(namespace string) ([]map[string]interface{}, error) {
	var updatedData []map[string]interface{}
	for _, data := range PodEvent {
		if data.Namespace == namespace {
			podStatus, _ := getMap(data)
			updatedData = append(updatedData, podStatus)
		}
	}
	return updatedData, nil
}

// StorePodData implements store.PodStateInterface
func (*FakePodState) StorePodData(data model.PodLogsData) {
	PodLogsData = append(PodLogsData, data)
}

// StorePodEventData implements store.PodStateInterface
func (*FakePodState) StorePodEventData(i int, data *model.PodEvent) error {
	PodEvent = append(PodEvent, data)
	return nil
}

// StorePodState implements store.PodStateInterface
func (*FakePodState) StorePodState(i int, data *model.EnvironmentState) error {
	EnvironmentState = append(EnvironmentState, data)
	return nil
}
