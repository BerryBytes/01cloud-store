package store

import (
	"github.com/berrybytes/01cloud-store/firestore"
	"github.com/berrybytes/01cloud-store/model"
	"github.com/berrybytes/01cloud-store/mongodb"
)

type ClusterWorkflowCollectionInterface interface {
	ClusterWOrkflow() ClusterWorkflowInterface
}

func (c *Store) ClusterWOrkflow() ClusterWorkflowInterface {
	if c.isFirestore() {
		return firestore.NewClusterWorkflow()
	}
	if isMongo() {
		return mongodb.NewMongoClusterWorkflow()
	}
	return nil
}

type ClusterWorkflowInterface interface {
	GetCreateClusterWorkflow(name string) (*model.ClusterWorkflowMetadata, error)
	GetClusterWorkflowDetail(namespace string, offset int, limit int) ([]*model.ClusterWorkflowMetadata, error)
	GetCreateClusterWorkflowLog(name string) (map[string]interface{}, error)
	StoreWorkflow(data model.PublishData)
	UpdateWorkflow(data model.PublishData)
	DeleteWorkflowByNamespace(namespace string) error
	DeleteWorkflowLogsByNamespace(namespace string) error
}
