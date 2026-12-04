package mongodb

import (
	"github.com/berrybytes/01cloud-store/constant"
	log "github.com/sirupsen/logrus"
)

type MongoLoadbalancer struct {
}

func NewMongoLoadbalancer() *MongoLoadbalancer {
	return &MongoLoadbalancer{}
}

func (c *MongoLoadbalancer) GetLoadbalancerStatus(namespace string) (map[string]interface{}, error) {
	data, err := GetData(constant.CollectionLoadBalancerDetail, namespace)
	if err != nil {
		return nil, err
	}
	return data, nil
}

func (c *MongoLoadbalancer) StoreLoadBalancerStatus(ns string, data map[string]interface{}) error {
	_, err := GetData(constant.CollectionLoadBalancerDetail, ns)
	if err != nil {
		err = CreateData(constant.CollectionLoadBalancerDetail, data)
		if err != nil {
			log.Errorf("Store:: %v\n", err)
			return err
		}
		return nil
	}
	err = UpdateData(constant.CollectionLoadBalancerDetail, data, ns)
	if err != nil {
		return err
	}
	return nil
}

func (c *MongoLoadbalancer) DeleteLoadbalancer(namespace string) error {
	err := DeleteByNamespace(constant.CollectionLoadBalancerDetail, namespace)
	if err != nil {
		return err
	}
	return nil
}
