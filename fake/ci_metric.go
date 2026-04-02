package fake

import (
	"encoding/json"
	"errors"

	"github.com/berrybytes/01cloud-store/constant"
	"github.com/berrybytes/01cloud-store/model"
)

type FakeCImetric struct{}

// DeleteMetrics implements store.CIMetricInterface
func (*FakeCImetric) DeleteMetrics(namespace string) error {
	var detail []map[string]interface{}
	for _, data := range CIMetrics {
		if data["namespace"] != namespace {
			detail = append(detail, data)
		}
	}
	CIMetrics = detail
	return nil
}

// GetCiMetrics implements store.CIMetricInterface
func (*FakeCImetric) GetCiMetrics(namespace string) (map[string]interface{}, error) {
	for _, data := range CIMetrics {
		if data["namespace"] == namespace {
			return data, nil
		}
	}
	return map[string]interface{}{}, nil
}

// UpdateMetrics implements store.CIMetricInterface
func (*FakeCImetric) UpdateMetrics(namespace string, metric string) error {
	d := model.CIMetrics{}
	for i, data := range CIMetrics {
		if data["namespace"] == namespace {
			jsonData, err := json.Marshal(data)
			if err != nil {
				return err
			}
			err = json.Unmarshal(jsonData, &d)
			if err != nil {
				return err
			}
			switch metric {
			case constant.Aborted:
				if d.NotBuild >= 0 {
					d.NotBuild--
				}
				d.Aborted++
			case constant.Success:
				d.Success++
			case constant.NotBuild:
				d.NotBuild++
				if d.NotBuild < 0 {
					d.NotBuild = 0
				}
			case constant.Unstable:
				d.Unstable++
			}
			var updateData map[string]interface{}
			bytes, _ := json.Marshal(d)
			_ = json.Unmarshal(bytes, &updateData)
			CIMetrics[i] = updateData
			return nil
		}
	}
	return errors.New("couldn't update metrix")
}
