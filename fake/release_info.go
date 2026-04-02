package fake

import (
	"encoding/json"

	"github.com/berrybytes/01cloud-store/model"
)

type FakeReleaseInfo struct{}

// DeleteReleaseMeta implements store.ReleaseInfoInterface
func (FakeReleaseInfo) DeleteReleaseMeta(releaseId string) error {
	var getData []model.K8sRelease
	for _, data := range K8sRelease {
		if data.ReleaseId != releaseId {
			getData = append(getData, data)
		}
	}
	K8sRelease = getData
	return nil
}

// DeleteRevison implements store.ReleaseInfoInterface
func (FakeReleaseInfo) DeleteRevison(namespace string) error {
	var getData []model.Release
	for _, data := range Release {
		if data.Namespace != namespace {
			getData = append(getData, data)
		}
	}
	Release = getData
	return nil
}

// GetData implements store.ReleaseInfoInterface
func (FakeReleaseInfo) GetData(releaseId string) (*model.K8sRelease, error) {
	for _, data := range K8sRelease {
		if data.ReleaseId == releaseId {
			return &data, nil
		}
	}
	return nil, nil
}

// GetRevisonData implements store.ReleaseInfoInterface
func (FakeReleaseInfo) GetRevisonData(namespace string) (*model.RevisionHistory, error) {
	var getData []model.Release
	for _, data := range Release {
		if data.Namespace == namespace {
			getData = append(getData, data)
		}
	}
	return &model.RevisionHistory{Release: getData}, nil
}

// StoreRelease implements store.ReleaseInfoInterface
func (FakeReleaseInfo) StoreRelease(releaseId string, data *model.HelmRelease, valuesString string, cname string) error {
	jsonString, _ := json.Marshal(data.Config)
	dataInfo := &model.Info{}
	dataByte, _ := json.Marshal(data.Info)
	err := json.Unmarshal(dataByte, dataInfo)
	if err != nil {
		return err
	}
	k8sreq := &model.K8sRelease{
		Name:         data.Name,
		Namespace:    data.Namespace,
		ReleaseId:    releaseId,
		Version:      data.Version,
		Manifest:     data.Manifest,
		Info:         dataInfo,
		Config:       string(jsonString),
		CName:        cname,
		ValuesString: valuesString,
	}
	K8sRelease = append(K8sRelease, *k8sreq)
	return nil
}

// StoreRevison implements store.ReleaseInfoInterface
func (FakeReleaseInfo) StoreRevison(tag string, result *model.HelmRelease) error {
	release := &model.Release{
		Name:          result.Name,
		Namespace:     result.Namespace,
		Description:   result.Info.Description,
		Status:        string(result.Info.Status),
		Version:       result.Version,
		Tag:           tag,
		FirstDeployed: result.Info.FirstDeployed,
		LastDeployed:  result.Info.LastDeployed,
	}
	Release = append(Release, *release)
	return nil
}
