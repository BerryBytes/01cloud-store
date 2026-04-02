package mongodb

import (
	"github.com/berrybytes/01cloud-store/constant"
	"github.com/berrybytes/01cloud-store/model"
)

type MongoActivity struct {
}

func NewMongoActivity() *MongoActivity {
	return &MongoActivity{}
}

func (c *MongoActivity) GetActivityLog(namespace, objectName string, offset uint64, limit uint64) ([]map[string]interface{}, error) {
	query := []model.Query{{
		QueryKey:   "metadata.namespace",
		QueryValue: namespace,
	}}
	if objectName != "" {
		query = append(query, model.Query{
			QueryKey:   "involvedObject.kind",
			QueryValue: objectName,
		})
	}
	orderData := model.GetOptions{
		SortBy:   -1,
		SortName: "metadata.creationTimestamp",
		Limit:    int64(limit),
		Page:     int64(offset),
		Query:    query,
	}
	data, err := GetFilteredData(constant.CollectionEventLog, orderData)
	if err != nil {
		return nil, err
	}
	return data, nil
}
