package mongodb

import (
	"github.com/berrybytes/01cloud-store/constant"
	"github.com/berrybytes/01cloud-store/model"
	"go.mongodb.org/mongo-driver/bson"
)

type MongoCronjob struct {
}

func NewMongoCronjob() *MongoCronjob {
	return &MongoCronjob{}
}

func (c *MongoCronjob) GetCronJobStatus(namespace string) ([]map[string]interface{}, error) {
	status, err := GetDataByNamespace(constant.CollectionCronJob, namespace)
	if err != nil {
		return nil, err
	}
	return status, nil

}

func (c *MongoCronjob) GetCronJobLogs(namespace string, name string, page int, limit int) ([]map[string]interface{}, error) {
	cronLogs, err := GetFilteredData(constant.CollectionCronJobLog, model.GetOptions{
		SortBy:   -1,
		SortName: "datetime",
		Limit:    int64(limit),
		Page:     int64(page),
		Query: []model.Query{
			{QueryKey: "namespace", QueryValue: namespace},
			{QueryKey: "owner", QueryValue: name},
		},
	})
	if err != nil {
		return nil, err
	}
	return cronLogs, nil
}

func (c *MongoCronjob) StoreCronJobLogs(data model.JobLog) error {
	err := CreateData(constant.CollectionCronJobLog, data)
	if err != nil {
		return err
	}
	return nil
}

func (c *MongoCronjob) StoreCronJob(job model.CronJobPublish) error {
	err := CreateData(constant.CollectionCronJob, job)
	if err != nil {
		return err
	}
	return nil
}

func (c *MongoCronjob) DeleteCronJob(namespace string, id uint) error {
	// CreateData always inserts, so remove every copy stored for this id.
	err := DeleteManyByFilter(constant.CollectionCronJob, bson.D{
		{Key: "namespace", Value: namespace},
		{Key: "id", Value: int64(id)},
	})
	if err != nil {
		return err
	}
	return nil
}

func (c *MongoCronjob) StoreJob(job model.JobPublish) error {
	err := CreateData(constant.CollectionCronJob, job)
	if err != nil {
		return err
	}
	return nil
}

func (c *MongoCronjob) DeleteCronJobLogs(namespace string, name string) error {
	err := DeleteManyByFilter(constant.CollectionCronJobLog, bson.D{
		{Key: "namespace", Value: namespace},
		{Key: "owner", Value: name},
	})
	if err != nil {
		return err
	}
	return nil
}

func (c *MongoCronjob) DeleteCronJobByNamespace(namespace string) error {
	err := DeleteByNamespace(constant.CollectionCronJob, namespace)
	if err != nil {
		return err
	}
	return nil
}

func (c *MongoCronjob) DeleteCronJobLogsByNamespace(namespace string) error {
	err := DeleteByNamespace(constant.CollectionCronJobLog, namespace)
	if err != nil {
		return err
	}
	return nil
}
