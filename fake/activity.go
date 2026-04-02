package fake

type FakeActivity struct {
}

// GetActivityLog implements store.ActivityInterface
func (*FakeActivity) GetActivityLog(namespace string, objectName string, offset uint64, limit uint64) ([]map[string]interface{}, error) {
	var detail []map[string]interface{}
	for _, data := range ActivityLog {
		if data.Namespace == namespace {
			log, _ := getMap(data)
			detail = append(detail, log)
		}
	}
	return detail, nil
}
