package store

import (
	firestore "github.com/berrybytes/01cloud-store/firestore"
	"github.com/berrybytes/01cloud-store/model"
	"github.com/berrybytes/01cloud-store/mongodb"
)

type CIWorkflowCollectionInterface interface {
	CIWOrkflow() CIWorkflowInterface
}

func (c *Store) CIWOrkflow() CIWorkflowInterface {
	if c.isFirestore() {
		return firestore.NewCIWorkflow()
	}
	if isMongo() {
		return mongodb.NewMongoCiWorkflow()
	}
	return nil
}

type CIWorkflowInterface interface {
	GetWorkflowDetail(namespace string, offset int, limit int) ([]*model.WorkflowMetadata, error)
	GetWorkflowLog(name string) (map[string]interface{}, error)
	GetLatestWorkflow(namespace string) (*model.WorkflowMetadata, error)
	GetWorkflowCount(namespace, startdate, enddate string) (int, error)
	GetWorkflow(name string) (map[string]interface{}, error)
	GetBuildImages(namespace string, offset int, limit int) ([]map[string]string, error)
	DeleteWorkflow(namespace string, workflowId string) error
	DeleteCIWorkflow(namespace string) error
	DeleteCIPodData(namespace string) error
	StoreWorkflow(data model.PublishDataCi) error
	UpdateWorkflow(data model.PublishDataCi) error
	StorePodData(data model.PodLogsData) error
}
