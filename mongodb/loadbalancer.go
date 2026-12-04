package mongodb

import (
	"github.com/berrybytes/01cloud-store/constant"
	log "github.com/sirupsen/logrus"
	"go.mongodb.org/mongo-driver/bson"
)

type MongoLoadbalancer struct {
}

func NewMongoLoadbalancer() *MongoLoadbalancer {
	return &MongoLoadbalancer{}
}

// lbFilter matches a namespace's loadbalancer document. Older documents were
// only reachable through a "name" field, so that is matched as well.
func lbFilter(ns string) bson.D {
	return bson.D{{Key: "$or", Value: []interface{}{
		bson.D{{Key: "namespace", Value: ns}},
		bson.D{{Key: "Namespace", Value: ns}},
		bson.D{{Key: "name", Value: ns}},
	}}}
}

func (c *MongoLoadbalancer) GetLoadbalancerStatus(namespace string) (map[string]interface{}, error) {
	data, err := GetOneByFilter(constant.CollectionLoadBalancerDetail, lbFilter(namespace))
	if err != nil {
		return nil, err
	}
	return data, nil
}

func (c *MongoLoadbalancer) StoreLoadBalancerStatus(ns string, data map[string]interface{}) error {
	doc := make(map[string]interface{}, len(data)+1)
	for k, v := range data {
		doc[k] = v
	}
	if _, ok := doc["namespace"]; !ok {
		doc["namespace"] = ns
	}
	if _, err := GetOneByFilter(constant.CollectionLoadBalancerDetail, lbFilter(ns)); err != nil {
		if err = CreateData(constant.CollectionLoadBalancerDetail, doc); err != nil {
			log.Errorf("Store:: %v\n", err)
			return err
		}
		return nil
	}
	return UpdateOneByFilter(constant.CollectionLoadBalancerDetail, doc, lbFilter(ns))
}

func (c *MongoLoadbalancer) DeleteLoadbalancer(namespace string) error {
	err := DeleteManyByFilter(constant.CollectionLoadBalancerDetail, lbFilter(namespace))
	if err != nil {
		return err
	}
	return nil
}
