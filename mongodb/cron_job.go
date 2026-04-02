package mongodb

import (
	"github.com/berrybytes/01cloud-store/constant"
	"github.com/berrybytes/01cloud-store/model"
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
	cronLogs, err := GetDataByNamespace(constant.CollectionCronJobLog, namespace)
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
	err := DeleteData(constant.CollectionCronJob, namespace)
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
	err := DeleteByNamespace(constant.CollectionCronJobLog, namespace)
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
