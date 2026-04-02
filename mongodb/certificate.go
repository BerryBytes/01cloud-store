package mongodb

import (
	"github.com/berrybytes/01cloud-store/constant"
	log "github.com/sirupsen/logrus"
)

type MongoCertificate struct {
}

func NewCertificate() *MongoCertificate {
	return &MongoCertificate{}
}

func (c *MongoCertificate) GetCertificateDetail(namespace string) ([]map[string]interface{}, error) {
	datas, err := GetDataByNamespace(constant.CollectionCertificateInfo, namespace)
	if err != nil {
		log.Error("Store :: ", err)
		return nil, err
	}
	return datas, nil
}

func (c *MongoCertificate) DeleteCertificateDetail(namespace string) error {
	err := DeleteByNamespace(constant.CollectionCertificateInfo, namespace)
	if err != nil {
		log.Error("Store :: ", err)
	}
	return nil
}

func (c *MongoCertificate) StoreCertificateDetail(data map[string]interface{}) error {
	err := CreateData(constant.CollectionCertificateInfo, data)
	if err != nil {
		log.Error("Store :: ", err)
		return err
	}
	return nil
}
