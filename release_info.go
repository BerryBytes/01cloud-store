package store

import (
	firestore "github.com/berrybytes/01cloud-store/firestore"
	"github.com/berrybytes/01cloud-store/model"
	"github.com/berrybytes/01cloud-store/mongodb"
)

type ReleaseInfoCollectionInterface interface {
	ReleaseInfo() ReleaseInfoInterface
}

func (c *Store) ReleaseInfo() ReleaseInfoInterface {
	if c.isFirestore() {
		return firestore.NewReleaseInfo()
	}
	if isMongo() {
		return mongodb.NewMongoReleaseInfo()
	}
	return nil
}

type ReleaseInfoInterface interface {
	GetData(releaseId string) (*model.K8sRelease, error)
	GetRevisonData(namespace string) (*model.RevisionHistory, error)
	DeleteReleaseMeta(releaseId string) error
	StoreRelease(releaseId string, data *model.HelmRelease, valuesString string, cname string) error
	StoreRevison(tag string, result *model.HelmRelease) error
	DeleteRevison(namespace string) error
}
