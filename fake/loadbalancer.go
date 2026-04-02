package fake

type FakeLoadbalancer struct{}

// DeleteLoadbalancer implements store.LoadbalancerInterface
func (*FakeLoadbalancer) DeleteLoadbalancer(namespace string) error {
	var updatedData []map[string]interface{}
	for _, data := range LoadBalancerStatus {
		if data["namespace"] != namespace {
			updatedData = append(updatedData, data)
		}
	}
	LoadBalancerStatus = updatedData
	return nil
}

// GetLoadbalancerStatus implements store.LoadbalancerInterface
func (*FakeLoadbalancer) GetLoadbalancerStatus(namespace string) (map[string]interface{}, error) {
	for _, data := range LoadBalancerStatus {
		if data["namespace"] == namespace {
			return data, nil
		}
	}
	return map[string]interface{}{}, nil
}

// StoreLoadBalancerStatus implements store.LoadbalancerInterface
func (*FakeLoadbalancer) StoreLoadBalancerStatus(ns string, data map[string]interface{}) error {
	LoadBalancerStatus = append(LoadBalancerStatus, data)
	return nil
}
