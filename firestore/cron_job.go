package firestore

import (
	"context"
	"fmt"

	"cloud.google.com/go/firestore"
	"github.com/berrybytes/01cloud-store/constant"
	"github.com/berrybytes/01cloud-store/model"
	log "github.com/sirupsen/logrus"
	"google.golang.org/api/iterator"
)

type FireCronJob struct {
	client *firestore.Client
}

func NewCronJob() *FireCronJob {
	return &FireCronJob{
		client: FireStoreClient(),
	}
}

func (c *FireCronJob) GetCronJobStatus(namespace string) ([]map[string]interface{}, error) {
	options := model.GetOptions{
		Query: []model.Query{{
			QueryKey:   "namespace",
			QueryValue: namespace,
		}},
	}
	collectionName := fmt.Sprintf("%s-%s", gCloudNS, constant.CollectionCronJob)
	data, err := Get(collectionName, options)
	if err != nil {
		log.Error("Store :: ", err)
		return nil, err
	}
	return data, nil
}

func (c *FireCronJob) GetCronJobLogs(namespace string, name string, page int, limit int) ([]map[string]interface{}, error) {
	ctx := context.Background()
	q := c.client.Collection(fmt.Sprintf("%s-%s", gCloudNS, constant.CollectionCronJobLog)).
		Where("namespace", "==", namespace).
		Where("owner", "==", name).
		OrderBy("datetime", firestore.Desc).
		Offset(page * limit).
		Limit(limit).
		Documents(ctx)
	var job []map[string]interface{}
	for {
		doc, err := q.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			log.Error("Error fetching next task:", err)
			break
		}

		data := doc.Data()
		job = append(job, data)

	}
	return job, nil
}

func (c *FireCronJob) StoreCronJobLogs(data model.JobLog) error {
	cName := fmt.Sprintf("%s-%s", gCloudNS, constant.CollectionCronJobLog)
	err := SaveOne(cName, data.PodName, data)
	if err != nil {
		return err
	}
	return nil
}

func (c *FireCronJob) StoreCronJob(job model.CronJobPublish) error {
	cName := fmt.Sprintf("%s-%s", gCloudNS, constant.CollectionCronJob)
	dName := fmt.Sprintf("%s-%d", job.Namespace, job.ID)
	err := SaveOne(cName, dName, job)
	if err != nil {
		log.Error("Store :: ", err)
		return err
	}
	return err
}

func (c *FireCronJob) DeleteCronJob(namespace string, id uint) error {
	cName := fmt.Sprintf("%s-%s", gCloudNS, constant.CollectionCronJob)
	dName := fmt.Sprintf("%s-%d", namespace, id)
	err := DeleteOne(cName, dName)
	if err != nil {
		log.Error("Store :: ", err)
		return err
	}
	return nil
}

func (c *FireCronJob) StoreJob(job model.JobPublish) error {
	cName := fmt.Sprintf("%s-%s", gCloudNS, constant.CollectionCronJob)
	dName := fmt.Sprintf("%s-%d", job.Namespace, job.ID)
	err := SaveOne(cName, dName, job)
	if err != nil {
		log.Error("Store :: ", err)
		return err
	}
	return nil
}

func (c *FireCronJob) DeleteCronJobLogs(namespace string, name string) error {
	ctx := context.Background()
	docs, err := c.client.Collection(fmt.Sprintf("%s-%s", gCloudNS, constant.CollectionCronJobLog)).
		Where("namespace", "==", namespace).
		Where("owner", "==", name).Documents(ctx).GetAll()
	if err != nil {
		log.Errorf("err %v", err)
		return err
	}
	for _, doc := range docs {
		_, err = doc.Ref.Delete(ctx)
		if err != nil {
			log.Errorf("err %v", err)
			return err
		}
	}
	return nil
}

func (c *FireCronJob) DeleteCronJobByNamespace(namespace string) error {
	cName := fmt.Sprintf("%s-%s", gCloudNS, constant.CollectionCronJob)
	err := DeleteAll(cName, namespace)
	if err != nil {
		log.Error("Store :: ", err)
		return err
	}
	return nil
}

func (c *FireCronJob) DeleteCronJobLogsByNamespace(namespace string) error {
	cName := fmt.Sprintf("%s-%s", gCloudNS, constant.CollectionCronJobLog)
	err := DeleteAll(cName, namespace)
	if err != nil {
		log.Error("Store :: ", err)
		return err
	}
	return nil
}
