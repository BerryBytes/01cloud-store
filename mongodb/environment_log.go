package mongodb

import (
	"github.com/berrybytes/01cloud-store/constant"
	"github.com/berrybytes/01cloud-store/model"
	log "github.com/sirupsen/logrus"
)

type MongoEnvironmentLog struct {
}

func NewMongoEnvironmentLog() *MongoEnvironmentLog {
	return &MongoEnvironmentLog{}
}

func (c *MongoEnvironmentLog) StoreEnvironmentLogs(data model.EnvironmentLog) error {
	err := CreateData(constant.EnvironmentLog, data)
	if err != nil {
		log.Error("Store :: ", err)
		return err
	}
	return nil
}

func (c *MongoEnvironmentLog) DeleteEnvironmentLogs(namespace string) error {
	err := DeleteByNamespace(constant.EnvironmentLog, namespace)
	if err != nil {
		log.Error("Store :: ", err)
		return err
	}
	return nil
}
