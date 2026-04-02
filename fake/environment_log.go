package fake

import "github.com/berrybytes/01cloud-store/model"

type FakeEnvironmentLog struct{}

// DeleteEnvironmentLogs implements store.EnvironmentLogInterface
func (*FakeEnvironmentLog) DeleteEnvironmentLogs(namespace string) error {
	var updateData []model.EnvironmentLog
	for _, data := range EnvironmentLogs {
		if data.Namespace != namespace {
			updateData = append(updateData, data)
		}
	}
	EnvironmentLogs = updateData
	return nil
}

// StoreEnvironmentLogs implements store.EnvironmentLogInterface
func (*FakeEnvironmentLog) StoreEnvironmentLogs(data model.EnvironmentLog) error {
	EnvironmentLogs = append(EnvironmentLogs, data)
	return nil
}
