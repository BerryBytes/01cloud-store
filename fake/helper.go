package fake

import "encoding/json"

func getMap(inf interface{}) (map[string]interface{}, error) {
	var data map[string]interface{}
	dataBytes, err := json.Marshal(inf)
	if err != nil {
		return nil, err
	}
	err = json.Unmarshal(dataBytes, &data)
	if err != nil {
		return nil, err
	}
	return data, nil
}
