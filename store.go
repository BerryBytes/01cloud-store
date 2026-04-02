package store

import (
	"os"

	mongodb "github.com/berrybytes/01cloud-store/mongodb"
	"github.com/joho/godotenv"
	"github.com/sirupsen/logrus"
)

// store := NewStore()
// 	data, _ := store.CIWOrkflow().GetWorkflow("")

type Store struct {
}

func NewStore() StoreInterface {
	err := godotenv.Load()
	if err != nil {
		logrus.Fatalf("Store :: Error getting env %v", err)
	}
	if isMongo() {
		mongodb.MongoDBClient()
	}
	return &Store{}
}

type StoreInterface interface {
	CIWorkflowCollectionInterface
	ActivityCollectionInterface
	CertificateCollectionInterface
	CIMetricCollectionInterface
	ClusterWorkflowCollectionInterface
	CronJobCollectionInterface
	EventCollectionInterface
	LoadbalancerCollectionInterface
	PodStateCollectionInterface
	ServiceCollectionInterface
	StorageCollectionInterface
	EnvironmentLogCollection
	ReleaseInfoCollectionInterface
}

func (s *Store) isFirestore() bool {
	return os.Getenv("STORE_TYPE") == "" || os.Getenv("STORE_TYPE") == "firestore"
}
func isMongo() bool {
	return os.Getenv("STORE_TYPE") == "mongo"
}
