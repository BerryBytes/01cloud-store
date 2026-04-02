package fake

import (
	"github.com/berrybytes/01cloud-store/model"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

var CertificateDetail []map[string]interface{}
var CIMetrics []map[string]interface{}
var CronJobPublish []model.CronJobPublish
var JobLogs []model.JobLog
var EnvironmentLogs []model.EnvironmentLog

var EventStatus []*metav1.Status
var ActivityLog []*corev1.Event

var LoadBalancerStatus []map[string]interface{}

var PodLogsData []model.PodLogsData
var PodEvent []*model.PodEvent
var EnvironmentState []*model.EnvironmentState
var StoragePublish []model.StoragePublish

type PersistanceStorageData struct {
	Namespace string
	Data      *corev1.PersistentVolumeClaimList
}

type ServiceList struct {
	Namespace string
	Data      *corev1.ServiceList
}

var StorageDataList []PersistanceStorageData

var ServiceListData []ServiceList

var Release []model.Release

var K8sRelease []model.K8sRelease

var PublishDataCi []model.PublishDataCi

var WorkflowMetadata []*model.WorkflowMetadata

var PublishData []model.PublishData
