package store

import (
	firestore "github.com/berrybytes/01cloud-store/firestore"
	"github.com/berrybytes/01cloud-store/mongodb"
)

type LoadbalancerCollectionInterface interface {
	Loadbalancer() LoadbalancerInterface
}

func (c *Store) Loadbalancer() LoadbalancerInterface {
	if c.isFirestore() {
		return firestore.NewLoadbalancer()
	}
	if isMongo() {
		return mongodb.NewMongoLoadbalancer()
	}
	return nil
}

type LoadbalancerInterface interface {
	StoreLoadBalancerStatus(ns string, data map[string]interface{}) error
	GetLoadbalancerStatus(namespace string) (map[string]interface{}, error)
	DeleteLoadbalancer(namespace string) error
}
