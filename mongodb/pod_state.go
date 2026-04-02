package mongodb

import (
	"strings"

	"github.com/berrybytes/01cloud-store/constant"
	"github.com/berrybytes/01cloud-store/model"
	log "github.com/sirupsen/logrus"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type MongoPodState struct{}

func NewMongoPodState() *MongoPodState {
	return &MongoPodState{}
}

func (c *MongoPodState) GetAddOnState(namespace string) ([]map[string]interface{}, error) {
	q, err := GetDataByNamespace(constant.CollectionPodState, namespace)
	if err != nil {
		return nil, err
	}
	var events []map[string]interface{}
	for _, doc := range q {
		if strings.Contains(doc["podname"].(string), "addon") {
			events = append(events, doc)
		}
	}
	return events, nil
}

func (c *MongoPodState) GetEnvironmentState(namespace string) ([]map[string]interface{}, string, bool, error) {
	q, err := GetDataByNamespace(constant.CollectionPodState, namespace)
	if err != nil {
		return nil, "", false, err
	}
	var events []map[string]interface{}
	var envState = "Pending"
	containerReady := map[string]bool{}
	for _, doc := range q {
		if !strings.HasPrefix(doc["podname"].(string), "dns") {
			if !strings.Contains(doc["podname"].(string), "addon") {
				if v, ok := doc["label_key"]; ok && v != nil && v.(string) == "env" {
					envState = doc["status"].(string)
				}
				log.Debug("Store :: environment state", doc)
				if doc["status"].(string) == "Running" {
					if conditions, ok := doc["condition"]; ok && conditions != nil {
						for _, value := range conditions.(primitive.A) {
							var key = value.(map[string]interface{})["name"].(string)
							if lastValue, ok := containerReady[key]; ok {
								if ready, ok := value.(map[string]interface{})["ready"]; ok && !lastValue && ready.(bool) {
									containerReady[key] = ready.(bool)
								}
							} else {
								if ready, ok := value.(map[string]interface{})["ready"]; ok {
									containerReady[key] = ready.(bool)
								}
							}
						}
					}
				}
			}
			events = append(events, doc)
		}
	}
	ready := len(containerReady) > 0
	for _, value := range containerReady {
		ready = ready && value
	}
	return events, envState, ready, nil

}

func (c *MongoPodState) GetPodStatus(namespace string) ([]map[string]interface{}, error) {
	q, err := GetDataByNamespace(constant.CollectionPodStatus, namespace)
	if err != nil {
		return nil, err
	}
	var events []map[string]interface{}
	for _, doc := range q {
		if !strings.HasPrefix(doc["podname"].(string), "dns") {
			events = append(events, doc)
		}
	}
	return events, nil
}

func (controller *MongoPodState) StorePodData(data model.PodLogsData) {
	if data.Log.Log == "" {
		return
	}
	doc, err := GetData(constant.CollectionClusterLog, data.Name)
	if err == nil {
		doc["logs"] = append(doc["logs"].(primitive.A), map[string]interface{}{
			"log": data.Log.Log,
		})

		err = UpdateData(constant.CollectionClusterLog, doc, data.Name)
		if err != nil {
			return
		}
	} else {
		log.Debug("Store :: Adding New record to create-cluster log")
		out := map[string]interface{}{
			"namespace": data.Namespace,
			"name":      data.Name,
			"type":      data.Type,
			"logs": []interface{}{map[string]interface{}{
				"log": data.Log.Log,
			}},
		}
		err = CreateData(constant.CollectionClusterLog, out)
		if err != nil {
			return
		}
	}
}

func (c *MongoPodState) DeletePodState(namespace string) []map[string]interface{} {
	datas, err := GetDataByNamespace(constant.CollectionPodState, namespace)
	if err != nil {
		return nil
	}
	err = DeleteByNamespace(constant.CollectionPodState, namespace)
	if err != nil {
		return nil
	}
	return datas
}

func (c *MongoPodState) DeletePodData(namespace string) error {
	_, err := GetDataByNamespace(constant.CollectionPodStatus, namespace)
	if err != nil {
		return nil
	}
	err = DeleteByNamespace(constant.CollectionPodStatus, namespace)
	if err != nil {
		return err
	}
	return nil
}

func (c *MongoPodState) StorePodState(i int, data *model.EnvironmentState) error {
	err := CreateData(constant.CollectionPodState, data)
	if err != nil {
		log.Error("Store :: ", err)
		return err
	}
	return nil
}

func (c *MongoPodState) StorePodEventData(i int, data *model.PodEvent) error {
	err := CreateData(constant.CollectionPodStatus, data)
	if err != nil {
		log.Errorf("Store :: %v\n", err)
		return err
	}
	return err
}
