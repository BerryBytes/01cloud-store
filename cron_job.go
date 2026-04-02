package store

import (
	firestore "github.com/berrybytes/01cloud-store/firestore"
	"github.com/berrybytes/01cloud-store/model"
	"github.com/berrybytes/01cloud-store/mongodb"
)

type CronJobCollectionInterface interface {
	CronJob() CronJobInterface
}

func (c *Store) CronJob() CronJobInterface {
	if c.isFirestore() {
		return firestore.NewCronJob()
	}
	if isMongo() {
		return mongodb.NewMongoCronjob()
	}
	return nil
}

type CronJobInterface interface {
	StoreCronJob(job model.CronJobPublish) error
	StoreJob(job model.JobPublish) error
	GetCronJobStatus(namespace string) ([]map[string]interface{}, error)
	GetCronJobLogs(namespace string, name string, page int, limit int) ([]map[string]interface{}, error)
	StoreCronJobLogs(data model.JobLog) error
	DeleteCronJob(namespace string, id uint) error
	DeleteCronJobByNamespace(namespace string) error
	DeleteCronJobLogs(namespace string, name string) error
	DeleteCronJobLogsByNamespace(namespace string) error
}
