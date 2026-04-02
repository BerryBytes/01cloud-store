package model

import (
	"time"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

type WorkflowMetadata struct {
	Workflow  Workflow          `json:"workflow,omitempty"`
	CIRequest CIRequest         `json:"ci_request"`
	Namespace string            `json:"namespace"`
	LogSteps  []LogSteps        `json:"log_steps,omitempty"`
	Pipeline  *CIPipeline       `json:"pipeline"`
	CloneEnv  *CloneEnvironment `json:"clone_environment"`
}

type Commit struct {
	SHA     string `json:"sha"`
	Message string `json:"message"`
	Author  string `json:"author"`
	Time    string `json:"time"`
}

type RepositoryImage struct {
	Name          string  `json:"name"`
	Repository    string  `json:"repository"`
	Tag           string  `json:"tag"`
	CommitMessage *Commit `json:"commit_message"`
}

type CIRequest struct {
	EnvironmentId     int64                   `json:"environment_id"`
	Namespace         string                  `json:"namespace,omitempty"`
	ConfigPath        string                  `json:"config_path,omitempty"`
	Name              string                  `json:"name,omitempty"`
	ImageRepoUsername string                  `json:"image_repo_username,omitempty"`
	ImageRepoPassword string                  `json:"image_repo_password,omitempty"`
	ImageRepoService  string                  `json:"image_repo_service,omitempty"`
	ImageRepoProject  string                  `json:"image_repo_project,omitempty"`
	ImageRepoProvider string                  `json:"image_repo_provider,omitempty"`
	GitUrl            string                  `json:"git_url,omitempty"`
	GitBranch         string                  `json:"git_branch,omitempty"`
	GitUserName       string                  `json:"git_username,omitempty"`
	GitAccessToken    string                  `json:"git_access_token,omitempty"`
	SubDirectory      string                  `json:"sub_directory,omitempty"`
	RepositoryImage   RepositoryImage         `json:"repository_image,omitempty"`
	PluginUrl         string                  `json:"plugin_url,omitempty"`
	Author            string                  `json:"author,omitempty"`
	CommitMessage     string                  `json:"commit_message,omitempty"`
	BaseImage         string                  `json:"base_image,omitempty"`
	BaseTag           string                  `json:"base_tag,omitempty"`
	BuildScript       string                  `json:"base_script,omitempty"`
	RunScript         string                  `json:"run_script,omitempty"`
	CloneEnv          *CloneEnvironment       `json:"clone_environment,omitempty"`
	CISteps           interface{}             `json:"ci_steps,omitempty"`
	CiFiles           *map[string]interface{} `json:"ci_files,omitempty"`
}

type LogSteps struct {
	Type string `json:"type"`
	Step int    `json:"step"`
}

type CloneEnvironment struct {
	Name                  string `json:"name,omitempty"`
	EnvId                 int64  `json:"id,omitempty"`
	OldEnvId              int64  `json:"old_env_id,omitempty"`
	IsResource            bool   `json:"is_resource,omitempty"`
	IsUserPermission      bool   `json:"is_user_permission,omitempty"`
	IsCronJob             bool   `json:"is_cron_job,omitempty"`
	IsCIConfig            bool   `json:"is_ci_config,omitempty"`
	IsCDConfig            bool   `json:"is_cd_config,omitempty"`
	IsBackupSetting       bool   `json:"is_backup_setting,omitempty"`
	IsAddon               bool   `json:"is_addon,omitempty"`
	IsPVC                 bool   `json:"is_pvc,omitempty"`
	IsBuildAndRunScript   bool   `json:"is_build_and_run_scrpt,omitempty"`
	IsHPASetting          bool   `json:"is_hpa_setting,omitempty"`
	IsEnvironmentVariable bool   `json:"is_environment_variable,omitempty"`
}

type ClusterWorkflowMetadata struct {
	Workflow  Workflow             `json:"workflow,omitempty"`
	CIRequest CreateClusterRequest `json:"ci_request"`
	Namespace string               `json:"namespace"`
	Type      string               `json:"type"`
	Pipeline  *ClusterPipeline     `json:"pipeline"`
}

type CreateClusterRequest struct {
	ID                int64       `json:"id,omitempty"`
	Name              string      `json:"name,omitempty"`
	Namespace         string      `json:"namespace,omitempty"`
	ConfigPath        string      `json:"config_path,omitempty"`
	ImageRepoUsername string      `json:"image_repo_username,omitempty"`
	ImageRepoPassword string      `json:"image_repo_password,omitempty"`
	ImageRepoService  string      `json:"image_repo_service,omitempty"`
	ImageRepoProject  string      `json:"image_repo_project,omitempty"`
	BucketAccessKey   string      `json:"bucket_access_key,omitempty"`
	BucketSecretKey   string      `json:"bucket_secret_key,omitempty"`
	UserAccessKey     string      `json:"user_access_key,omitempty"`
	UserSecretKey     string      `json:"user_secret_key,omitempty"`
	BucketName        string      `json:"bucket_name,omitempty"`
	BucketPath        string      `json:"bucket_path,omitempty"`
	Type              string      `json:"type,omitempty"`
	Region            string      `json:"region,omitempty"`
	HelmFileString    string      `json:"helm_file_string,omitempty"`
	KubeConfigString  string      `json:"kube_config_string,omitempty"`
	SubscriptonID     string      `json:"subscription_id"`
	VClusterAPIKEY    string      `json:"vcluster_api_key"`
	ZeroneAPIKEY      string      `json:"zerone_api_key"`
	KubeVersion       string      `json:"kube_version"`
	Custom            interface{} `json:"custom"`
}

type JobLog struct {
	Log       string    `json:"log"`
	Status    string    `json:"status"`
	Owner     string    `json:"owner"`
	Type      string    `json:"type"`
	PodName   string    `json:"podname"`
	Namespace string    `json:"namespace"`
	DateTime  time.Time `json:"datetime"`
}

type PublishData struct {
	Workflow  Workflow              `json:"workflow,omitempty"`
	CIRequest *CreateClusterRequest `json:"ci_request"`
	Name      string                `json:"name"`
	Namespace string                `json:"namespace"`
	Type      string                `json:"type"`
	Pipeline  *ClusterPipeline      `json:"pipeline"`
}

type PodLogsData struct {
	Namespace string   `json:"namespace"`
	Name      string   `json:"name"`
	Status    string   `json:"status"`
	Type      string   `json:"type"`
	Log       LogModel `json:"log,omitempty"`
}

type LogModel struct {
	LogSteps `json:"log_steps"`
	Log      string `json:"log"`
}

type CronJobPublish struct {
	ID        int         `json:"id"`
	Success   bool        `json:"success"`
	Message   string      `json:"message"`
	Namespace string      `json:"namespace"`
	Data      interface{} `json:"data"`
}

type JobPublish struct {
	ID        int         `json:"id"`
	Success   bool        `json:"success"`
	Message   string      `json:"message"`
	Namespace string      `json:"namespace"`
	Data      interface{} `json:"data"`
}

type PublishDataCi struct {
	Workflow  Workflow          `json:"workflow,omitempty"`
	CIRequest *CIRequest        `json:"ci_request"`
	Name      string            `json:"name"`
	Namespace string            `json:"namespace"`
	LogSteps  []LogSteps        `json:"log_steps"`
	Pipeline  interface{}       `json:"pipeline"`
	CloneEnv  *CloneEnvironment `json:"clone_environment"`
}

type CIMetrics struct {
	Name     string `json:"name"`
	Success  int    `json:"success"`
	Aborted  int    `json:"aborted"`
	NotBuild int    `json:"not_build"`
	Unstable int    `json:"unstable"`
}

type StoragePublish struct {
	ID        int                           `json:"id"`
	Success   bool                          `json:"success"`
	Message   string                        `json:"message"`
	Namespace string                        `json:"namespace"`
	Data      *corev1.PersistentVolumeClaim `json:"data"`
}

type EnvironmentLog struct {
	Type      string    `json:"type"`
	Success   bool      `json:"success"`
	Message   string    `json:"message"`
	ReleaseId string    `json:"release_id"`
	Error     string    `json:"error"`
	Time      time.Time `json:"time"`
	Namespace string    `json:"namespace"`
}

type Workflow struct {
	metav1.TypeMeta   `json:"type_meta"`
	metav1.ObjectMeta `json:"object_meta"`
	Spec              WorkflowSpec   `json:"spec"`
	Status            WorkflowStatus `json:"status"`
}

type NodePhase string
type WorkflowStatus struct {
	Phase           NodePhase   `json:"phase"`
	StartedAt       metav1.Time `json:"started_at"`
	FinishedAt      metav1.Time `json:"finished_at"`
	Message         string      `json:"message"`
	CompressedNodes string      `json:"compressed_nodes"`
}

type EnvironmentState struct {
	Namespace string                   `json:"namespace"`
	PodName   string                   `json:"podname"`
	Status    string                   `json:"status"`
	ReleaseId string                   `json:"release_id"`
	Label     string                   `json:"label"`
	LabelKey  string                   `json:"label_key"`
	Condition []corev1.ContainerStatus `json:"condition"`
}

type K8sRelease struct {
	ReleaseId    string `json:"release_id"`
	Name         string `json:"name"`
	Namespace    string `json:"namespace"`
	Version      int    `json:"version"`
	Manifest     string `json:"manifest"`
	Info         *Info  `json:"info"`
	Config       string `json:"config"`
	CName        string `json:"cname"`
	ValuesString string `json:"values_string"`
}
type Status string

type Info struct {
	FirstDeployed time.Time `json:"first_deployed"`
	LastDeployed  time.Time `json:"last_deployed"`
	Deleted       time.Time `json:"deleted "`
	Description   string    `json:"description"`
	Status        Status    `json:"status"`
	Notes         string    `json:"notes"`
}

type PodEvent struct {
	Namespace string           `json:"namespace"`
	PodName   string           `json:"podname"`
	StartedAt time.Time        `json:"started_at"`
	Status    string           `json:"status"`
	Log       string           `json:"log"`
	PodStatus corev1.PodStatus `json:"podstatus"`
}

type WorkflowSpec struct {
}

type RevisionHistory struct {
	Release []Release `json:"releases"`
}

type Release struct {
	Name          string    `json:"name"`
	Namespace     string    `json:"namespace"`
	Description   string    `json:"description"`
	Status        string    `json:"status"`
	Version       int       `json:"version"`
	Tag           string    `json:"tag"`
	FirstDeployed time.Time `json:"first_deployed"`
	LastDeployed  time.Time `json:"last_deployed"`
}

type HelmRelease struct {
	Name      string                 `json:"name"`
	Info      *Info                  `json:"info"`
	Config    map[string]interface{} `json:"config"`
	Manifest  string                 `json:"manifest"`
	Version   int                    `json:"version"`
	Namespace string                 `json:"namespace"`
}

type GetOptions struct {
	SortBy   int
	SortName string
	Limit    int64
	Page     int64
	Query    []Query
}
type Query struct {
	QueryKey   string
	QueryValue string
}

type CIPipeline struct {
	Name           string      `json:"name"`
	Namespace      string      `json:"namespace"`
	Runner         string      `json:"runner"`
	Message        string      `json:"message"`
	Tasks          []Task      `json:"tasks"`
	CreationTime   metav1.Time `json:"creation_time"`
	CompletionTime metav1.Time `json:"completion_time"`
	Status         string      `json:"status"`
	Custom         interface{} `json:"custom"`
}

type Task struct {
	Name           string      `json:"name"`
	RunAfter       []string    `json:"run_after"`
	Status         string      `json:"status"`
	CreationTime   metav1.Time `json:"creation_time"`
	CompletionTime metav1.Time `json:"completion_time"`
	Steps          []Step      `json:"steps"`
}

type Step struct {
	Name           string      `json:"name"`
	Status         string      `json:"status"`
	CreationTime   metav1.Time `json:"creation_time"`
	CompletionTime metav1.Time `json:"completion_time"`
}

type ClusterPipeline struct {
	Name           string      `json:"name"`
	Namespace      string      `json:"namespace"`
	Runner         string      `json:"runner"`
	Message        string      `json:"message"`
	Tasks          []Task      `json:"tasks"`
	CreationTime   metav1.Time `json:"creation_time"`
	CompletionTime metav1.Time `json:"completion_time"`
	Status         string      `json:"status"`
	Custom         interface{} `json:"custom"`
}
