package fake

import (
	"encoding/json"

	"github.com/berrybytes/01cloud-store/model"
)

type FakeCronJob struct{}

// DeleteCronJob implements store.CronJobInterface
func (*FakeCronJob) DeleteCronJob(namespace string, id uint) error {
	var detail []model.CronJobPublish
	for _, data := range CronJobPublish {
		if data.Namespace != namespace && uint(data.ID) == id {
			detail = append(detail, data)
		}
	}
	CronJobPublish = detail
	return nil
}

// DeleteCronJobByNamespace implements store.CronJobInterface
func (*FakeCronJob) DeleteCronJobByNamespace(namespace string) error {
	var detail []model.CronJobPublish
	for _, data := range CronJobPublish {
		if data.Namespace != namespace {
			detail = append(detail, data)
		}
	}
	CronJobPublish = detail
	return nil
}

// DeleteCronJobLogs implements store.CronJobInterface
func (*FakeCronJob) DeleteCronJobLogs(namespace string, name string) error {
	var detail []model.JobLog
	for _, data := range JobLogs {
		if data.Namespace != namespace && data.PodName != name {
			detail = append(detail, data)
		}
	}
	JobLogs = detail
	return nil
}

// DeleteCronJobLogsByNamespace implements store.CronJobInterface
func (*FakeCronJob) DeleteCronJobLogsByNamespace(namespace string) error {
	var detail []model.JobLog
	for _, data := range JobLogs {
		if data.Namespace != namespace {
			detail = append(detail, data)
		}
	}
	JobLogs = detail
	return nil
}

// GetCronJobLogs implements store.CronJobInterface
func (*FakeCronJob) GetCronJobLogs(namespace string, name string, page int, limit int) ([]map[string]interface{}, error) {
	var detail []map[string]interface{}
	for _, data := range JobLogs {
		if data.Namespace == namespace {
			job, _ := getMap(data)
			detail = append(detail, job)
		}
	}
	return detail, nil
}

// GetCronJobStatus implements store.CronJobInterface
func (*FakeCronJob) GetCronJobStatus(namespace string) ([]map[string]interface{}, error) {
	var detail []map[string]interface{}
	for _, data := range CronJobPublish {
		if data.Namespace == namespace {
			job, _ := getMap(data)
			detail = append(detail, job)
		}
	}
	return detail, nil
}

// StoreCronJob implements store.CronJobInterface
func (*FakeCronJob) StoreCronJob(job model.CronJobPublish) error {
	CronJobPublish = append(CronJobPublish, job)
	return nil
}

// StoreCronJobLogs implements store.CronJobInterface
func (*FakeCronJob) StoreCronJobLogs(data model.JobLog) error {
	JobLogs = append(JobLogs, data)
	return nil
}

// StoreJob implements store.CronJobInterface
func (*FakeCronJob) StoreJob(job model.JobPublish) error {
	var data model.CronJobPublish
	dataBytes, err := json.Marshal(job)
	if err != nil {
		return err
	}
	err = json.Unmarshal(dataBytes, &data)
	if err != nil {
		return err
	}
	CronJobPublish = append(CronJobPublish, data)
	return nil
}
