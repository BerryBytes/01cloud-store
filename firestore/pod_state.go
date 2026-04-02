package firestore

import (
	"fmt"
	"strings"

	"cloud.google.com/go/firestore"
	"github.com/berrybytes/01cloud-store/constant"
	"github.com/berrybytes/01cloud-store/model"
	log "github.com/sirupsen/logrus"
)

type FirePodState struct {
	client *firestore.Client
}

func NewPodState() *FirePodState {
	return &FirePodState{
		client: FireStoreClient(),
	}
}

func (c *FirePodState) GetAddOnState(namespace string) ([]map[string]interface{}, error) {
	options := model.GetOptions{
		Query: []model.Query{{
			QueryKey:   "namespace",
			QueryValue: namespace,
		}}}
	cName := fmt.Sprintf("%s-%s", gCloudNS, constant.CollectionPodState)
	data, err := Get(cName, options)
	if err != nil {
		log.Error("Store :: ", err)
		return nil, err
	}
	return data, nil
}

func (c *FirePodState) GetEnvironmentState(namespace string) ([]map[string]interface{}, string, bool, error) {
	cName := fmt.Sprintf("%s-%s", gCloudNS, constant.CollectionPodState)
	options := model.GetOptions{
		Query: []model.Query{{
			QueryKey:   "namespace",
			QueryValue: namespace,
		}}}
	data, err := Get(cName, options)
	if err != nil {
		log.Error("Store :: ", err)
		return nil, "", false, err
	}
	var events []map[string]interface{}
	var envState = "Pending"
	containerReady := map[string]bool{}
	for _, item := range data {
		if !strings.HasPrefix(item["podname"].(string), "dns") {
			if !strings.Contains(item["podname"].(string), fmt.Sprintf("%s-%s", gCloudNS, "addon")) {
				if v, ok := item["label_key"]; ok && v != nil && v.(string) == "env" {
					envState = item["status"].(string)
				}
				if item["status"].(string) == "Running" {
					if conditions, ok := item["condition"]; ok {
						for _, value := range conditions.([]interface{}) {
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
					} else if conditions, ok := item["Condition"]; ok {
						for _, value := range conditions.([]interface{}) {
							var key = value.(map[string]interface{})["name"].(string)
							if lastValue, ok := containerReady[key]; ok {
								if ready, ok := value.(map[string]interface{})["Ready"]; ok && !lastValue && ready.(bool) {
									containerReady[key] = ready.(bool)
								}
							} else {
								if ready, ok := value.(map[string]interface{})["Ready"]; ok {
									containerReady[key] = ready.(bool)
								}
							}
						}
					}
				}
			}
			events = append(events, item)
		}
	}
	ready := len(containerReady) > 0
	for _, value := range containerReady {
		ready = ready && value
	}
	return events, envState, ready, nil
}

func (c *FirePodState) GetPodStatus(namespace string) ([]map[string]interface{}, error) {
	cName := fmt.Sprintf("%s-%s", gCloudNS, constant.CollectionPodStatus)
	options := model.GetOptions{
		Query: []model.Query{{
			QueryKey:   "namespace",
			QueryValue: namespace,
		}}}
	data, err := Get(cName, options)
	if err != nil {
		log.Error("Store :: ", err)
		return nil, err
	}
	var events []map[string]interface{}
	for _, item := range data {
		if !strings.HasPrefix(item["podname"].(string), "dns") {
			events = append(events, item)
		}
	}
	return events, nil
}

func (controller *FirePodState) StorePodData(data model.PodLogsData) {
	if data.Log.Log == "" {
		return
	}
	cName := fmt.Sprintf("%s-%s", gCloudNS, constant.CollectionClusterLog)
	response, err := GetOne(cName, data.Name)
	if err == nil {
		out := map[string]interface{}{
			"logs": append(response["logs"].([]interface{}), map[string]interface{}{
				"log": data.Log.Log,
			}),
		}
		err := Update(cName, data.Name, out)
		if err != nil {
			log.Error("Store :: ", err)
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
		err := Update(cName, data.Name, out)
		if err != nil {
			log.Error("Store :: ", err)
		}
	}
}

func (c *FirePodState) DeletePodState(namespace string) []map[string]interface{} {
	options := model.GetOptions{
		Query: []model.Query{{
			QueryKey:   "namespace",
			QueryValue: namespace,
		}},
	}
	cName := fmt.Sprintf("%s-%s", gCloudNS, constant.CollectionPodState)
	data, err := Get(cName, options)
	if err != nil {
		log.Error("Store :: ", err)
		return nil
	}
	err = DeleteAll(cName, namespace)
	if err != nil {
		log.Error("Store :: ", err)
		return nil
	}
	return data
}

func (c *FirePodState) DeletePodData(namespace string) error {
	cName := fmt.Sprintf("%s-%s", gCloudNS, constant.CollectionPodStatus)
	err := DeleteAll(cName, namespace)
	if err != nil {
		log.Error("Store :: ", err)
		return err
	}
	return nil
}

func (c *FirePodState) StorePodState(i int, data *model.EnvironmentState) error {
	cName := fmt.Sprintf("%s-%s", gCloudNS, constant.CollectionPodState)
	err := Save(cName, data)
	if err != nil {
		log.Errorf("Store :: %v\n", err)
		return err
	}
	return nil
}

func (c *FirePodState) StorePodEventData(i int, data *model.PodEvent) error {
	cName := fmt.Sprintf("%s-%s", gCloudNS, constant.CollectionPodStatus)
	err := Save(cName, data)
	if err != nil {
		log.Errorf("Store :: %v\n", err)
		return err
	}
	return nil
}
