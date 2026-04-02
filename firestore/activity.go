package firestore

import (
	"fmt"

	"cloud.google.com/go/firestore"
	"github.com/berrybytes/01cloud-store/constant"
	"github.com/berrybytes/01cloud-store/model"
	log "github.com/sirupsen/logrus"
)

type FireActivity struct {
	client *firestore.Client
}

func NewActivity() *FireActivity {
	return &FireActivity{
		client: FireStoreClient(),
	}
}

func (c *FireActivity) GetActivityLog(namespace, objectName string, offset uint64, limit uint64) ([]map[string]interface{}, error) {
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
	cName := fmt.Sprintf("%s-%s", gCloudNS, constant.CollectionEventLog)
	data, err := Get(cName, orderData)
	if err != nil {
		log.Error("Store :: Error fetching next task:", err)
		return nil, err
	}
	return data, nil
}
