package firestore

import (
	"fmt"

	"cloud.google.com/go/firestore"
	"github.com/berrybytes/01cloud-store/constant"
	"github.com/berrybytes/01cloud-store/model"
	log "github.com/sirupsen/logrus"
)

type FireCertificate struct {
	client *firestore.Client
}

func NewCertificate() *FireCertificate {
	return &FireCertificate{
		client: FireStoreClient(),
	}
}

func (c *FireCertificate) GetCertificateDetail(namespace string) ([]map[string]interface{}, error) {
	orderData := model.GetOptions{
		Query: []model.Query{{
			QueryKey:   "namespace",
			QueryValue: namespace,
		}},
	}
	cName := fmt.Sprintf("%s-%s", gCloudNS, constant.CollectionCertificateInfo)
	data, err := Get(cName, orderData)
	if err != nil {
		log.Error("Store :: Error fetching next task:", err)
		return nil, err
	}
	return data, err

}

func (c *FireCertificate) DeleteCertificateDetail(namespace string) error {
	cName := fmt.Sprintf("%s-%s", gCloudNS, constant.CollectionCertificateInfo)
	err := DeleteAll(cName, namespace)
	if err != nil {
		log.Error("Store :: ", err)
		return err
	}
	return nil
}

func (c *FireCertificate) StoreCertificateDetail(data map[string]interface{}) error {
	cName := fmt.Sprintf("%s-%s", gCloudNS, constant.CollectionCertificateInfo)
	err := Save(cName, data)
	if err != nil {
		log.Error("Store :: ", err)
		return err
	}
	return nil
}
