package main

import (
	store "github.com/berrybytes/01cloud-store/fake"
	"github.com/berrybytes/01cloud-store/model"
	"github.com/sirupsen/logrus"
)

func main() {
	fakeStore := store.NewFakeStore()
	log := []model.LogSteps{
		{
			Type: "type",
			Step: 0,
		},
	}
	err := fakeStore.CIWOrkflow().StoreWorkflow(model.PublishDataCi{
		Name:      "test-name",
		Namespace: "test-namespace",
		LogSteps:  log,
	})
	if err != nil {
		logrus.Error("Store :: Error saving data")
	}
	err = fakeStore.CIWOrkflow().UpdateWorkflow(model.PublishDataCi{
		Name:      "test-nameUpdated name",
		Namespace: "test-namespace-updated",
		LogSteps:  log,
	})
	if err != nil {
		logrus.Error("Store :: Error Updating data")
	}
	getData, err := fakeStore.CIWOrkflow().GetWorkflowDetail("test-namespace", 0, 0)
	if err != nil {
		logrus.Error("Store :: Error getting data")
	}
	logrus.Debug("Store :: Data Lists :: ", getData[0])

	err = fakeStore.CIWOrkflow().DeleteCIWorkflow("test-namespace")
	if err != nil {
		logrus.Error("Store :: Error Deteating data", err)
	}
}
