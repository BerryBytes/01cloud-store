package fake

import (
	store "github.com/berrybytes/01cloud-store"
)

type FakeStore struct {
}

// CIWOrkflow implements store.StoreInterface
func (*FakeStore) CIWOrkflow() store.CIWorkflowInterface {
	return &FakeCIWorkflow{}
}

// Activity implements store.StoreInterface
func (*FakeStore) Activity() store.ActivityInterface {
	return &FakeActivity{}
}

// Certificate implements store.StoreInterface
func (*FakeStore) Certificate() store.CertificateInterface {
	return &FakeCertificate{}
}

// CIMetric implements store.StoreInterface
func (*FakeStore) CIMetric() store.CIMetricInterface {
	return &FakeCImetric{}
}

// ClusterWOrkflow implements store.StoreInterface
func (*FakeStore) ClusterWOrkflow() store.ClusterWorkflowInterface {
	return &FakeClusterWorkflow{}
}

// CronJob implements store.StoreInterface
func (*FakeStore) CronJob() store.CronJobInterface {
	return &FakeCronJob{}
}

// Event implements store.StoreInterface
func (*FakeStore) Event() store.EventInterface {
	return &FakeEvent{}
}

// Loadbalancer implements store.StoreInterface
func (*FakeStore) Loadbalancer() store.LoadbalancerInterface {
	return &FakeLoadbalancer{}
}

// PodState implements store.StoreInterface
func (*FakeStore) PodState() store.PodStateInterface {
	return &FakePodState{}
}

// Service implements store.StoreInterface
func (*FakeStore) Service() store.ServiceInterface {
	return &FakeService{}
}

// Storage implements store.StoreInterface
func (*FakeStore) Storage() store.StorageInterface {
	return &FakeStorage{}
}

// EnvironmentLog implements store.StoreInterface
func (*FakeStore) EnvironmentLog() store.EnvironmentLogInterface {
	return &FakeEnvironmentLog{}
}

// ReleaseInfo implements store.StoreInterface
func (*FakeStore) ReleaseInfo() store.ReleaseInfoInterface {
	return FakeReleaseInfo{}
}

func NewFakeStore() store.StoreInterface {
	return &FakeStore{}
}
