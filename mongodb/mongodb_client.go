package mongodb

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"sync"
	"time"

	"github.com/berrybytes/01cloud-store/model"
	log "github.com/sirupsen/logrus"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var mongoClient *mongo.Client
var mongoDB string
var mutex sync.Mutex

func MongoDBClient() *mongo.Client {
	if mongoClient == nil {
		mongoClient = mongodbClient()
	}
	return mongoClient
}

func mongodbClient() *mongo.Client {
	mongoURL := os.Getenv("MONGO_URL")
	mongoDB = os.Getenv("MONGO_DB")
	mutex = sync.Mutex{}
	if mongoURL != "" {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		serverAPIOptions := options.ServerAPI(options.ServerAPIVersion1)
		clientOptions := options.Client().
			ApplyURI(mongoURL).
			SetServerAPIOptions(serverAPIOptions)
		client, err := mongo.Connect(ctx, clientOptions)
		if err != nil {
			log.Fatalf("Store :: Failed to create mongo client: %v", err)
		}
		log.Info("Store :: Initialized mongodb")
		return client
	}
	log.Fatal("Store :: mongo url not found")
	return nil
}

func GetData(cName, filterName string) (map[string]interface{}, error) {
	collection := GetCollection(mongoDB, cName)
	filter := bson.D{{Key: "$or", Value: []interface{}{
		bson.D{{Key: "name", Value: filterName}},
		bson.D{{Key: "Name", Value: filterName}},
	}}}
	var result map[string]interface{}
	err := collection.FindOne(context.TODO(), filter).Decode(&result)
	if err != nil {
		return nil, err
	}
	return result, nil
}

func GetAllData(cName string) ([]map[string]interface{}, error) {
	collection := GetCollection(mongoDB, cName)
	findOptions := options.Find()
	var results []map[string]interface{}
	cur, err := collection.Find(context.TODO(), bson.D{{}}, findOptions)
	if err != nil {
		return nil, err
	}
	defer func() { _ = cur.Close(context.TODO()) }()
	for cur.Next(context.TODO()) {
		var elem map[string]interface{}
		err := cur.Decode(&elem)
		if err != nil {
			log.Fatal(err)
		}
		results = append(results, elem)
	}
	if err := cur.Err(); err != nil {
		return nil, err
	}
	return results, nil
}

func GetDataByNamespace(cName, filterName string) ([]map[string]interface{}, error) {
	collection := GetCollection(mongoDB, cName)
	findOptions := options.Find()
	filter := bson.D{{Key: "$or", Value: []interface{}{
		bson.D{{Key: "namespace", Value: filterName}},
		bson.D{{Key: "Namespace", Value: filterName}},
	}}}
	var results []map[string]interface{}
	cur, err := collection.Find(context.TODO(), filter, findOptions)
	if err != nil {
		return nil, err
	}
	defer func() { _ = cur.Close(context.TODO()) }()
	for cur.Next(context.TODO()) {
		var elem map[string]interface{}
		err := cur.Decode(&elem)
		if err != nil {
			log.Fatal(err)
		}
		results = append(results, elem)
	}
	if err := cur.Err(); err != nil {
		return nil, err
	}
	return results, nil
}

func GetFilteredData(cName string, opt model.GetOptions) ([]map[string]interface{}, error) {
	collection := GetCollection(mongoDB, cName)
	findOptions := options.Find()
	var filter bson.D
	if opt.Limit > 0 {
		findOptions = findOptions.SetLimit(opt.Limit)
	}
	if opt.Page > 0 {
		findOptions = findOptions.SetSkip(opt.Limit * opt.Page)
	}

	if len(opt.SortName) > 0 && (opt.SortBy == -1 || opt.SortBy == 1) {
		findOptions = findOptions.SetSort(bson.D{{Key: opt.SortName, Value: opt.SortBy}})
	}
	for _, query := range opt.Query {
		filter = append(filter, bson.E{Key: query.QueryKey, Value: query.QueryValue})
	}
	var results []map[string]interface{}
	cur, err := collection.Find(context.TODO(), filter, findOptions)
	if err != nil {
		return nil, err
	}
	defer func() { _ = cur.Close(context.TODO()) }()
	for cur.Next(context.TODO()) {
		var elem map[string]interface{}
		err := cur.Decode(&elem)
		if err != nil {
			log.Fatal(err)
		}
		results = append(results, elem)
	}
	if err := cur.Err(); err != nil {
		return nil, err
	}
	return results, nil
}

func CreateData(cName string, data interface{}) error {
	mutex.Lock()
	defer mutex.Unlock()
	var res map[string]interface{}
	dataByte, _ := json.Marshal(data)
	if err := json.Unmarshal(dataByte, &res); err != nil {
		return errors.New("can't convert interface{} to map")
	}
	collection := GetCollection(mongoDB, cName)
	_, err := collection.InsertOne(context.TODO(), res)
	if err != nil {
		return err
	}
	return nil
}

func UpdateData(cName string, data interface{}, filterName string) error {
	mutex.Lock()
	defer mutex.Unlock()
	collection := GetCollection(mongoDB, cName)
	var res map[string]interface{}
	dataByte, _ := json.Marshal(data)
	if err := json.Unmarshal(dataByte, &res); err != nil {
		return errors.New("can't convert interface{} to map")
	}
	filter := bson.D{{Key: "$or", Value: []interface{}{
		bson.D{{Key: "name", Value: filterName}},
		bson.D{{Key: "Name", Value: filterName}},
	}}}
	update := bson.D{
		{Key: "$set", Value: res},
	}
	delete(res, "_id")
	_, err := collection.UpdateOne(context.TODO(), filter, update)
	if err != nil {
		return err
	}
	return nil
}

func DeleteData(cName, name string) error {
	mutex.Lock()
	defer mutex.Unlock()
	collection := GetCollection(mongoDB, cName)
	filter := bson.D{{Key: "$or", Value: []interface{}{
		bson.D{{Key: "name", Value: name}},
		bson.D{{Key: "Name", Value: name}},
	}}}
	_, err := collection.DeleteOne(context.TODO(), filter)
	if err != nil {
		return err
	}
	return nil
}

func DeleteByNamespace(cName, namespace string) error {
	mutex.Lock()
	defer mutex.Unlock()
	collection := GetCollection(mongoDB, cName)
	filter := bson.D{{Key: "$or", Value: []interface{}{
		bson.D{{Key: "Namespace", Value: namespace}},
		bson.D{{Key: "namespace", Value: namespace}},
	}}}
	_, err := collection.DeleteMany(context.TODO(), filter)
	if err != nil {
		return err
	}
	return nil
}

func GetCollection(dbName, cName string) *mongo.Collection {
	return mongoClient.Database(dbName).Collection(cName)
}

func ToBson(v interface{}) (doc *bson.D, err error) {
	data, err := bson.Marshal(v)
	if err != nil {
		return
	}

	err = bson.Unmarshal(data, &doc)
	return
}

// GetOneByFilter returns the first document matching filter, honouring opts
// (e.g. a sort so the result is deterministic when several match).
func GetOneByFilter(cName string, filter bson.D, opts ...*options.FindOneOptions) (map[string]interface{}, error) {
	collection := GetCollection(mongoDB, cName)
	var result map[string]interface{}
	if err := collection.FindOne(context.TODO(), filter, opts...).Decode(&result); err != nil {
		return nil, err
	}
	return result, nil
}

// UpdateOneByFilter $sets data on the first document matching filter.
func UpdateOneByFilter(cName string, data interface{}, filter bson.D) error {
	mutex.Lock()
	defer mutex.Unlock()
	var res map[string]interface{}
	dataByte, _ := json.Marshal(data)
	if err := json.Unmarshal(dataByte, &res); err != nil {
		return errors.New("can't convert interface{} to map")
	}
	delete(res, "_id")
	_, err := GetCollection(mongoDB, cName).UpdateOne(context.TODO(), filter, bson.D{{Key: "$set", Value: res}})
	return err
}

// DeleteManyByFilter deletes every document matching filter.
func DeleteManyByFilter(cName string, filter bson.D) error {
	mutex.Lock()
	defer mutex.Unlock()
	_, err := GetCollection(mongoDB, cName).DeleteMany(context.TODO(), filter)
	return err
}

// toMap converts v to a map via its JSON form (same shape CreateData stores).
func toMap(v interface{}) (map[string]interface{}, error) {
	var res map[string]interface{}
	dataByte, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(dataByte, &res); err != nil {
		return nil, errors.New("can't convert interface{} to map")
	}
	return res, nil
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
