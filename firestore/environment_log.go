package firestore

import (
	"fmt"

	"cloud.google.com/go/firestore"
	"github.com/berrybytes/01cloud-store/constant"
	"github.com/berrybytes/01cloud-store/model"
	log "github.com/sirupsen/logrus"
)

type FireEnvironmentLog struct {
	client *firestore.Client
}

func NewEnvironmentLog() *FireEnvironmentLog {
	return &FireEnvironmentLog{
		client: FireStoreClient(),
	}
}

func (c *FireEnvironmentLog) StoreEnvironmentLogs(data model.EnvironmentLog) error {
	cName := fmt.Sprintf("%s-%s", gCloudNS, constant.EnvironmentLog)
	err := Save(cName, data)
	if err != nil {
		log.Error("Store :: ", err)
		return err
	}
	return nil
}

func (c *FireEnvironmentLog) DeleteEnvironmentLogs(namespace string) error {
	cName := fmt.Sprintf("%s-%s", gCloudNS, constant.EnvironmentLog)
	err := DeleteAll(cName, namespace)
	if err != nil {
		log.Error("Store :: ", err)
		return nil
	}
	return nil
}
