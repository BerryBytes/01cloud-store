package firestore

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"sync"

	"cloud.google.com/go/firestore"
	"github.com/berrybytes/01cloud-store/model"
	log "github.com/sirupsen/logrus"
)

var fsClient *firestore.Client
var gCloudNS string
var mutex sync.Mutex

func FireStoreClient() *firestore.Client {
	if fsClient == nil {
		fsClient = fireStoreClient()
	}
	return fsClient
}

func fireStoreClient() *firestore.Client {
	projectID := os.Getenv("GCLOUD_PROJECT")
	gCloudNS = os.Getenv("GCLOUD_NAMESPACE")
	mutex = sync.Mutex{}
	if projectID != "" {
		client, err := firestore.NewClient(context.Background(), projectID)
		if err != nil {
			log.Fatalf("Failed to create client: %v", err)
		}
		return client
	}
	log.Fatal("Project id not found")
	return nil
}

func Save(cName string, data interface{}) error {
	ctx := context.Background()
	fsClient := FireStoreClient()
	mutex.Lock()
	defer mutex.Unlock()
	mapData, err := ConvertDataToMap(data)
	if err != nil {
		log.Error("Store :: ", err)
		return err
	}
	_, err = fsClient.Collection(cName).
		NewDoc().Set(ctx, mapData)
	if err != nil {
		log.Error("Store :: ", err)
		return err
	}
	return nil
}

func SaveOne(cName, dName string, data interface{}) error {
	ctx := context.Background()
	fsClient := FireStoreClient()
	mutex.Lock()
	defer mutex.Unlock()
	mapData, err := ConvertDataToMap(data)
	if err != nil {
		log.Error("Store :: ", err)
		return err
	}
	_, err = fsClient.Collection(cName).
		Doc(dName).Set(ctx, mapData)
	if err != nil {
		log.Error("Store :: ", err)
		return err
	}
	return nil
}

func Get(cName string, options model.GetOptions) ([]map[string]interface{}, error) {
	ctx := context.Background()
	fsClient := FireStoreClient()
	query := fsClient.Collection(cName).Query
	for _, singleQuery := range options.Query {
		if len(singleQuery.QueryKey) > 0 && len(singleQuery.QueryValue) > 0 {
			query = query.Where(singleQuery.QueryKey, "==", singleQuery.QueryValue)
		}
	}
	if len(options.SortName) > 0 && (options.SortBy == -1 || options.SortBy == 1) {
		sort := firestore.Desc
		if options.SortBy == 1 {
			sort = firestore.Asc
		}
		query = query.OrderBy(options.SortName, sort)
	}
	if options.Limit > 0 {
		query = query.Limit(int(options.Limit))
	}
	if options.Page > 0 || options.Page == 0 {
		query = query.Offset(int(options.Page) * int(options.Limit))
	}
	datas, err := query.Documents(ctx).GetAll()
	if err != nil {
		log.Error("Store :: ", err)
		return nil, err
	}

	var dataList []map[string]interface{}
	for _, item := range datas {
		dataList = append(dataList, item.Data())
	}
	return dataList, nil

}

func GetOne(cName, dName string) (map[string]interface{}, error) {
	ctx := context.Background()
	fsClient := FireStoreClient()
	q, err := fsClient.Collection(cName).
		Doc(dName).Get(ctx)
	if err != nil {
		log.Error("Store :: ", err)
		return nil, err
	}
	return q.Data(), nil
}

func DeleteAll(cName, namespace string) error {
	ctx := context.Background()
	fsClient := FireStoreClient()
	mutex.Lock()
	defer mutex.Unlock()
	docs, err := fsClient.Collection(cName).
		Where("namespace", "==", namespace).Documents(ctx).GetAll()
	if err != nil {
		log.Error("Store :: ", err)
		return err
	}
	for _, d := range docs {
		_, err := d.Ref.Delete(ctx)
		if err != nil {
			log.Error("Store :: ", err)
			return err
		}
	}
	return nil
}

func DeleteOne(cName, dName string) error {
	ctx := context.Background()
	fsClient := FireStoreClient()
	mutex.Lock()
	defer mutex.Unlock()
	data, err := fsClient.Collection(cName).
		Doc(dName).Get(ctx)
	if err != nil {
		log.Error("Store :: ", err)
		return err
	}
	_, err = data.Ref.Delete(ctx)
	if err != nil {
		log.Error("Store :: ", err)
		return err
	}
	return nil
}

func Update(cName, dName string, data interface{}) error {
	mutex.Lock()
	defer mutex.Unlock()
	ctx := context.Background()
	fsClient := FireStoreClient()
	mapData, err := ConvertDataToMap(data)
	if err != nil {
		log.Error("Store :: ", err)
		return err
	}
	_, err = fsClient.Collection(cName).
		Doc(dName).Set(ctx, mapData, firestore.MergeAll)
	if err != nil {
		log.Error("Store :: ", err)
		return err
	}
	return nil
}

func ConvertDataToMap(data interface{}) (map[string]interface{}, error) {
	var res map[string]interface{}
	dataByte, _ := json.Marshal(data)
	if err := json.Unmarshal(dataByte, &res); err != nil {
		return nil, errors.New("can't convert interface{} to map")
	}
	return res, nil
}

// DeleteDoc deletes a document by id. Deleting a missing document is not an error.
func DeleteDoc(cName, dName string) error {
	mutex.Lock()
	defer mutex.Unlock()
	_, err := FireStoreClient().Collection(cName).Doc(dName).Delete(context.Background())
	if err != nil {
		log.Error("Store :: ", err)
	}
	return err
}

// DeleteWhere deletes every document whose field equals value.
func DeleteWhere(cName, field string, value interface{}) error {
	ctx := context.Background()
	mutex.Lock()
	defer mutex.Unlock()
	docs, err := FireStoreClient().Collection(cName).Where(field, "==", value).Documents(ctx).GetAll()
	if err != nil {
		log.Error("Store :: ", err)
		return err
	}
	for _, d := range docs {
		if _, err := d.Ref.Delete(ctx); err != nil {
			log.Error("Store :: ", err)
			return err
		}
	}
	return nil
}

// str returns m[key] as a string, or "" when it is missing or not a string.
func str(m map[string]interface{}, key string) string {
	s, _ := m[key].(string)
	return s
}

// collectReadiness folds container statuses into ready (name -> ready). A
// container counts as ready once any status reports it ready.
func collectReadiness(ready map[string]bool, conditions []interface{}, readyKey string) {
	for _, value := range conditions {
		cond, ok := value.(map[string]interface{})
		if !ok {
			continue
		}
		key := str(cond, "name")
		r, ok := cond[readyKey].(bool)
		if !ok {
			continue
		}
		if last, seen := ready[key]; !seen || (!last && r) {
			ready[key] = r
		}
	}
}
