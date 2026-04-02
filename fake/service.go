package fake

import corev1 "k8s.io/api/core/v1"

type FakeService struct{}

// DeleteServiceData implements store.ServiceInterface
func (*FakeService) DeleteServiceData(namespace string) error {
	var updateData []ServiceList
	for _, data := range ServiceListData {
		if data.Namespace != namespace {
			updateData = append(updateData, data)
		}
	}
	ServiceListData = updateData
	return nil
}

// StoreServiceData implements store.ServiceInterface
func (f *FakeService) StoreServiceData(data *corev1.ServiceList, namespace string) error {
	err := f.DeleteServiceData(namespace)
	if err != nil {
		return err
	}
	detail := ServiceList{Namespace: namespace, Data: data}
	ServiceListData = append(ServiceListData, detail)
	return nil
}
