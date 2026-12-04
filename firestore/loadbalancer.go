package firestore

import (
	"fmt"

	"cloud.google.com/go/firestore"
	"github.com/berrybytes/01cloud-store/constant"
	log "github.com/sirupsen/logrus"
)

type FireLoadbalancer struct {
	client *firestore.Client
}

func NewLoadbalancer() *FireLoadbalancer {
	return &FireLoadbalancer{
		client: FireStoreClient(),
	}
}

func (c *FireLoadbalancer) GetLoadbalancerStatus(namespace string) (map[string]interface{}, error) {
	cName := fmt.Sprintf("%s-%s", gCloudNS, constant.CollectionLoadBalancerDetail)
	data, err := GetOne(cName, namespace)
	if err != nil {
		return nil, err
	}
	return data, nil
}

func (c *FireLoadbalancer) StoreLoadBalancerStatus(ns string, data map[string]interface{}) error {
	cName := fmt.Sprintf("%s-%s", gCloudNS, constant.CollectionLoadBalancerDetail)
	err := SaveOne(cName, ns, data)
	if err != nil {
		log.Errorf("Store :: %v\n", err)
		return err
	}
	return nil
}

func (c *FireLoadbalancer) DeleteLoadbalancer(namespace string) error {
	cName := fmt.Sprintf("%s-%s", gCloudNS, constant.CollectionLoadBalancerDetail)
	err := DeleteAll(cName, namespace)
	if err != nil {
		log.Error("Store :: ", err)
		return err
	}
	return nil
}
