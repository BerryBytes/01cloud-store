//go:build e2e

// Package e2e runs every StoreInterface method against real backends:
// MongoDB and the Firestore emulator (see docker-compose.yml).
//
//	make e2e            # starts the backends, runs the suite, tears down
//
// Each scenario runs once per backend with an isolated namespace, and asserts
// the behaviour the interface promises (store -> get -> update -> delete).
package e2e

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	store "github.com/berrybytes/01cloud-store"
	"github.com/berrybytes/01cloud-store/constant"
	fs "github.com/berrybytes/01cloud-store/firestore"
	"github.com/berrybytes/01cloud-store/model"
	mdb "github.com/berrybytes/01cloud-store/mongodb"
	"github.com/sirupsen/logrus"
	"go.mongodb.org/mongo-driver/bson/primitive"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

const fsNamespace = "e2e"

var (
	s       store.StoreInterface
	mongoDB string
)

func setenv(k, v string) {
	if err := os.Setenv(k, v); err != nil {
		panic(err)
	}
}

func setDefault(k, v string) {
	if os.Getenv(k) == "" {
		setenv(k, v)
	}
}

func TestMain(m *testing.M) {
	logrus.SetLevel(logrus.WarnLevel)

	mongoDB = fmt.Sprintf("e2e_%d", time.Now().UnixNano())
	setDefault("MONGO_URL", "mongodb://localhost:27017")
	setenv("MONGO_DB", mongoDB)
	setDefault("FIRESTORE_EMULATOR_HOST", "localhost:8681")
	setDefault("GCLOUD_PROJECT", "e2e-project")
	setenv("GCLOUD_NAMESPACE", fsNamespace)

	// NewStore requires a .env file in the working directory.
	dir, err := os.MkdirTemp("", "store-e2e")
	if err != nil {
		panic(err)
	}
	if err := os.WriteFile(filepath.Join(dir, ".env"), []byte("# e2e\n"), 0o600); err != nil {
		panic(err)
	}
	if err := os.Chdir(dir); err != nil {
		panic(err)
	}

	// Initialise with mongo so the mongo client is created; the firestore
	// client is created lazily. Backend is then picked per call via STORE_TYPE.
	setenv("STORE_TYPE", "mongo")
	s = store.NewStore()

	code := m.Run()

	_ = mdb.MongoDBClient().Database(mongoDB).Drop(context.Background())
	_ = os.RemoveAll(dir)
	os.Exit(code)
}

var backends = []string{"mongo", "firestore"}

// each runs fn once per backend, in an isolated namespace, turning panics in
// the library into test failures instead of killing the binary.
func each(t *testing.T, fn func(t *testing.T, backend, ns string)) {
	for _, b := range backends {
		t.Run(b, func(t *testing.T) {
			setenv("STORE_TYPE", b)
			ns := fmt.Sprintf("ns-%s-%d", b, time.Now().UnixNano())
			defer func() {
				if r := recover(); r != nil {
					t.Errorf("panic: %v", r)
				}
			}()
			fn(t, b, ns)
		})
	}
}

// docs returns every raw document of a collection whose value at path == want.
func docs(t *testing.T, backend, coll, path, want string) []map[string]interface{} {
	t.Helper()
	var all []map[string]interface{}
	var err error
	if backend == "mongo" {
		all, err = mdb.GetAllData(coll)
	} else {
		all, err = fs.Get(fsNamespace+"-"+coll, model.GetOptions{})
	}
	if err != nil {
		t.Fatalf("listing %s: %v", coll, err)
	}
	var out []map[string]interface{}
	for _, d := range all {
		if v, ok := lookup(d, path); ok && fmt.Sprint(v) == want {
			out = append(out, d)
		}
	}
	return out
}

func lookup(v interface{}, path string) (interface{}, bool) {
	for _, p := range strings.Split(path, ".") {
		switch c := v.(type) {
		case map[string]interface{}:
			v = c[p]
		case primitive.M:
			v = c[p]
		case primitive.D:
			v = nil
			for _, e := range c {
				if e.Key == p {
					v = e.Value
				}
			}
		case []interface{}, primitive.A:
			arr, _ := c.([]interface{})
			if a, ok := c.(primitive.A); ok {
				arr = a
			}
			i, err := strconv.Atoi(p)
			if err != nil || i >= len(arr) {
				return nil, false
			}
			v = arr[i]
		default:
			return nil, false
		}
	}
	return v, v != nil
}

func wantLen(t *testing.T, what string, got, want int) {
	t.Helper()
	if got != want {
		t.Errorf("%s: got %d, want %d", what, got, want)
	}
}

func noErr(t *testing.T, what string, err error) {
	t.Helper()
	if err != nil {
		t.Errorf("%s: unexpected error: %v", what, err)
	}
}

func now() time.Time { return time.Now().UTC().Truncate(time.Second) }

// ---------------------------------------------------------------------------

func TestCertificate(t *testing.T) {
	each(t, func(t *testing.T, _, ns string) {
		c := s.Certificate()
		noErr(t, "store a", c.StoreCertificateDetail(map[string]interface{}{"namespace": ns, "name": "cert-a"}))
		noErr(t, "store b", c.StoreCertificateDetail(map[string]interface{}{"namespace": ns, "name": "cert-b"}))
		got, err := c.GetCertificateDetail(ns)
		noErr(t, "get", err)
		wantLen(t, "certificates after store", len(got), 2)

		noErr(t, "delete", c.DeleteCertificateDetail(ns))
		got, _ = c.GetCertificateDetail(ns)
		wantLen(t, "certificates after delete", len(got), 0)
	})
}

func TestCIMetric(t *testing.T) {
	each(t, func(t *testing.T, _, ns string) {
		m := s.CIMetric()
		for _, ev := range []string{constant.Success, constant.Success, constant.NotBuild, constant.Aborted, constant.Unstable} {
			noErr(t, "update "+ev, m.UpdateMetrics(ns, ev))
		}
		got, err := m.GetCiMetrics(ns)
		noErr(t, "get", err)
		for k, want := range map[string]string{"success": "2", "aborted": "1", "not_build": "0", "unstable": "1"} {
			if v := fmt.Sprint(got[k]); v != want {
				t.Errorf("metric %s: got %s, want %s", k, v, want)
			}
		}

		noErr(t, "delete", m.DeleteMetrics(ns))
		if got, err := m.GetCiMetrics(ns); err == nil && got != nil {
			t.Errorf("metrics still present after DeleteMetrics: %v", got)
		}
	})
}

func TestCronJob(t *testing.T) {
	each(t, func(t *testing.T, _, ns string) {
		c := s.CronJob()
		noErr(t, "store cronjob 1", c.StoreCronJob(model.CronJobPublish{ID: 1, Namespace: ns, Success: true, Message: "ok"}))
		noErr(t, "store job 2", c.StoreJob(model.JobPublish{ID: 2, Namespace: ns, Success: true, Message: "ok"}))
		st, err := c.GetCronJobStatus(ns)
		noErr(t, "status", err)
		wantLen(t, "cron jobs after store", len(st), 2)

		noErr(t, "delete id 1", c.DeleteCronJob(ns, 1))
		st, _ = c.GetCronJobStatus(ns)
		wantLen(t, "cron jobs after DeleteCronJob(id=1)", len(st), 1)

		noErr(t, "log backup", c.StoreCronJobLogs(model.JobLog{Owner: "backup", PodName: ns + "-backup-1", Namespace: ns, Log: "done", DateTime: now()}))
		noErr(t, "log other", c.StoreCronJobLogs(model.JobLog{Owner: "other", PodName: ns + "-other-1", Namespace: ns, Log: "done", DateTime: now()}))
		logs, err := c.GetCronJobLogs(ns, "backup", 0, 10)
		noErr(t, "logs", err)
		wantLen(t, "GetCronJobLogs(owner=backup)", len(logs), 1)

		noErr(t, "delete backup logs", c.DeleteCronJobLogs(ns, "backup"))
		logs, _ = c.GetCronJobLogs(ns, "other", 0, 10)
		wantLen(t, "logs of owner=other after DeleteCronJobLogs(backup)", len(logs), 1)

		noErr(t, "delete logs by ns", c.DeleteCronJobLogsByNamespace(ns))
		logs, _ = c.GetCronJobLogs(ns, "other", 0, 10)
		wantLen(t, "logs after DeleteCronJobLogsByNamespace", len(logs), 0)

		noErr(t, "delete by ns", c.DeleteCronJobByNamespace(ns))
		st, _ = c.GetCronJobStatus(ns)
		wantLen(t, "cron jobs after DeleteCronJobByNamespace", len(st), 0)
	})
}

func TestEnvironmentLog(t *testing.T) {
	each(t, func(t *testing.T, b, ns string) {
		e := s.EnvironmentLog()
		noErr(t, "store", e.StoreEnvironmentLogs(model.EnvironmentLog{Namespace: ns, Type: "deploy", Success: true, Time: now()}))
		wantLen(t, "env logs after store", len(docs(t, b, constant.EnvironmentLog, "namespace", ns)), 1)
		noErr(t, "delete", e.DeleteEnvironmentLogs(ns))
		wantLen(t, "env logs after delete", len(docs(t, b, constant.EnvironmentLog, "namespace", ns)), 0)
	})
}

func TestEventAndActivity(t *testing.T) {
	each(t, func(t *testing.T, _, ns string) {
		e := s.Event()
		for i, kind := range []string{"Pod", "Deployment"} {
			ev := &corev1.Event{
				ObjectMeta:     metav1.ObjectMeta{Name: fmt.Sprintf("ev-%d", i), Namespace: ns, CreationTimestamp: metav1.NewTime(now().Add(time.Duration(i) * time.Second))},
				InvolvedObject: corev1.ObjectReference{Kind: kind, Namespace: ns, Name: "web"},
				Reason:         "Scheduled",
			}
			noErr(t, "store event", e.StoreEventData(ev))
		}
		noErr(t, "store event error", e.StoreEventError(&metav1.Status{Status: "Failure", Message: "boom"}))

		a := s.Activity()
		all, err := a.GetActivityLog(ns, "", 0, 10)
		noErr(t, "activity", err)
		wantLen(t, "activity (all kinds)", len(all), 2)
		pods, _ := a.GetActivityLog(ns, "Pod", 0, 10)
		wantLen(t, "activity (kind=Pod)", len(pods), 1)
		page, _ := a.GetActivityLog(ns, "", 0, 1)
		wantLen(t, "activity limit=1", len(page), 1)

		noErr(t, "delete events", e.DeleteEventData(ns))
		all, _ = a.GetActivityLog(ns, "", 0, 10)
		wantLen(t, "activity after DeleteEventData", len(all), 0)
	})
}

func TestLoadbalancer(t *testing.T) {
	each(t, func(t *testing.T, _, ns string) {
		l := s.Loadbalancer()
		noErr(t, "store", l.StoreLoadBalancerStatus(ns, map[string]interface{}{"namespace": ns, "status": "pending"}))
		noErr(t, "store again", l.StoreLoadBalancerStatus(ns, map[string]interface{}{"namespace": ns, "status": "ready"}))
		got, err := l.GetLoadbalancerStatus(ns)
		noErr(t, "get", err)
		if fmt.Sprint(got["status"]) != "ready" {
			t.Errorf("status: got %v, want ready", got["status"])
		}
		noErr(t, "delete", l.DeleteLoadbalancer(ns))
		if got, err := l.GetLoadbalancerStatus(ns); err == nil && got != nil {
			t.Errorf("loadbalancer still present after delete: %v", got)
		}
	})
}

func TestService(t *testing.T) {
	each(t, func(t *testing.T, b, ns string) {
		sv := s.Service()
		list := &corev1.ServiceList{Items: []corev1.Service{{ObjectMeta: metav1.ObjectMeta{Name: "web", Namespace: ns}}}}
		noErr(t, "store", sv.StoreServiceData(list, ns))
		wantLen(t, "services after store", len(docs(t, b, constant.CollectionHelmService, "items.0.metadata.namespace", ns)), 1)
		noErr(t, "store again", sv.StoreServiceData(list, ns))
		wantLen(t, "services after storing twice (should replace)", len(docs(t, b, constant.CollectionHelmService, "items.0.metadata.namespace", ns)), 1)
		noErr(t, "delete", sv.DeleteServiceData(ns))
		wantLen(t, "services after delete", len(docs(t, b, constant.CollectionHelmService, "items.0.metadata.namespace", ns)), 0)
	})
}

func TestStorage(t *testing.T) {
	each(t, func(t *testing.T, _, ns string) {
		st := s.Storage()
		for _, id := range []int{1, 2} {
			pvc := &corev1.PersistentVolumeClaim{ObjectMeta: metav1.ObjectMeta{Name: fmt.Sprintf("pvc-%d", id), Namespace: ns}}
			noErr(t, "store", st.StorageData(model.StoragePublish{ID: id, Namespace: ns, Success: true, Data: pvc}))
		}
		got, err := st.GetStorageState(ns)
		noErr(t, "get", err)
		wantLen(t, "storage after store", len(got), 2)

		noErr(t, "delete by id", st.DeleteStorageDataById(ns, 1))
		got, _ = st.GetStorageState(ns)
		wantLen(t, "storage after DeleteStorageDataById(1)", len(got), 1)

		st.SetStorageData(ns, &corev1.PersistentVolumeClaimList{Items: []corev1.PersistentVolumeClaim{{ObjectMeta: metav1.ObjectMeta{Name: "pvc-x", Namespace: ns}}}})
		got, _ = st.GetStorageState(ns)
		wantLen(t, "storage after SetStorageData (replaces)", len(got), 1)

		noErr(t, "delete all", st.DeleteStorageDataAll(ns))
		got, _ = st.GetStorageState(ns)
		wantLen(t, "storage after DeleteStorageDataAll", len(got), 0)
	})
}

func TestReleaseInfo(t *testing.T) {
	each(t, func(t *testing.T, _, ns string) {
		r := s.ReleaseInfo()
		relID := ns + "-rel"
		helm := &model.HelmRelease{
			Name: "myapp", Namespace: ns, Version: 1, Manifest: "---",
			Config: map[string]interface{}{"replicas": 2},
			Info:   &model.Info{Status: "deployed", Description: "Install complete", FirstDeployed: now(), LastDeployed: now()},
		}
		noErr(t, "store release", r.StoreRelease(relID, helm, "replicas: 2", "app.example.com"))
		got, err := r.GetData(relID)
		noErr(t, "get release", err)
		if got != nil && (got.ReleaseId != relID || got.Name != "myapp" || got.CName != "app.example.com") {
			t.Errorf("release mismatch: %+v", got)
		}

		noErr(t, "store revision", r.StoreRevison("v1", helm))
		rev, err := r.GetRevisonData(ns)
		noErr(t, "get revisions", err)
		if rev != nil {
			wantLen(t, "revisions", len(rev.Release), 1)
		}

		noErr(t, "delete revisions", r.DeleteRevison(ns))
		rev, _ = r.GetRevisonData(ns)
		if rev != nil {
			wantLen(t, "revisions after delete", len(rev.Release), 0)
		}

		noErr(t, "delete release", r.DeleteReleaseMeta(relID))
		if got, err := r.GetData(relID); err == nil && got != nil {
			t.Errorf("release still present after delete: %+v", got)
		}
	})
}

func TestPodState(t *testing.T) {
	each(t, func(t *testing.T, _, ns string) {
		p := s.PodState()
		pods := []*model.EnvironmentState{
			{Namespace: ns, PodName: "web-1", Status: "Running", LabelKey: "env", Condition: []corev1.ContainerStatus{{Name: "app", Ready: true}}},
			{Namespace: ns, PodName: "addon-mysql-0", Status: "Running"},
			{Namespace: ns, PodName: "dns-abc", Status: "Running"},
		}
		for i, pod := range pods {
			noErr(t, "store pod state", p.StorePodState(i, pod))
		}
		addons, err := p.GetAddOnState(ns)
		noErr(t, "addon state", err)
		wantLen(t, "addon pods", len(addons), 1)

		events, state, ready, err := p.GetEnvironmentState(ns)
		noErr(t, "env state", err)
		wantLen(t, "env state pods (dns excluded)", len(events), 2)
		if state != "Running" || !ready {
			t.Errorf("env state: got (%q, ready=%v), want (Running, true)", state, ready)
		}

		noErr(t, "pod event", p.StorePodEventData(0, &model.PodEvent{Namespace: ns, PodName: "web-1", Status: "Running", StartedAt: now()}))
		status, err := p.GetPodStatus(ns)
		noErr(t, "pod status", err)
		wantLen(t, "pod status", len(status), 1)

		deleted := p.DeletePodState(ns)
		wantLen(t, "DeletePodState returned docs", len(deleted), 3)
		events, _, _, _ = p.GetEnvironmentState(ns)
		wantLen(t, "env state after DeletePodState", len(events), 0)

		noErr(t, "delete pod data", p.DeletePodData(ns))
		status, _ = p.GetPodStatus(ns)
		wantLen(t, "pod status after DeletePodData", len(status), 0)

		// Cluster logs: StorePodData appends to create-cluster-log.
		name := ns + "-cluster"
		p.StorePodData(model.PodLogsData{Namespace: ns, Name: name, Type: "create", Log: model.LogModel{Log: "line 1"}})
		p.StorePodData(model.PodLogsData{Namespace: ns, Name: name, Type: "create", Log: model.LogModel{Log: "line 2"}})
		lg, err := s.ClusterWOrkflow().GetCreateClusterWorkflowLog(name)
		noErr(t, "cluster log", err)
		if logs, ok := lookup(lg, "logs"); ok {
			n := 0
			switch l := logs.(type) {
			case []interface{}:
				n = len(l)
			case primitive.A:
				n = len(l)
			}
			wantLen(t, "cluster log lines", n, 2)
		} else {
			t.Errorf("cluster log has no logs field: %v", lg)
		}
		noErr(t, "delete cluster logs", s.ClusterWOrkflow().DeleteWorkflowLogsByNamespace(ns))
		if lg, err := s.ClusterWOrkflow().GetCreateClusterWorkflowLog(name); err == nil && lg != nil {
			t.Errorf("cluster log still present after delete")
		}
	})
}

func TestClusterWorkflow(t *testing.T) {
	each(t, func(t *testing.T, _, ns string) {
		c := s.ClusterWOrkflow()
		name := ns + "-wf"
		data := model.PublishData{
			Name: name, Namespace: ns, Type: "create",
			CIRequest: &model.CreateClusterRequest{Name: name, ImageRepoPassword: "secret", BucketSecretKey: "secret"},
			Pipeline:  &model.ClusterPipeline{Name: name, Status: "Running", CreationTime: metav1.NewTime(now())},
		}
		c.StoreWorkflow(data)
		got, err := c.GetCreateClusterWorkflow(name)
		noErr(t, "get", err)
		if got == nil || got.Namespace != ns || got.Pipeline == nil || got.Pipeline.Status != "Running" {
			t.Fatalf("stored workflow mismatch: %+v", got)
		}

		data.Pipeline.Status = "Succeeded"
		c.UpdateWorkflow(data)
		got, _ = c.GetCreateClusterWorkflow(name)
		if got == nil || got.Pipeline == nil || got.Pipeline.Status != "Succeeded" {
			t.Errorf("update not applied: %+v", got)
		}

		list, err := c.GetClusterWorkflowDetail(ns, 0, 10)
		noErr(t, "detail", err)
		wantLen(t, "cluster workflows", len(list), 1)
		if len(list) == 1 && (list[0].CIRequest.ImageRepoPassword != "" || list[0].CIRequest.BucketSecretKey != "") {
			t.Errorf("secrets not stripped from GetClusterWorkflowDetail")
		}

		noErr(t, "delete", c.DeleteWorkflowByNamespace(ns))
		list, _ = c.GetClusterWorkflowDetail(ns, 0, 10)
		wantLen(t, "cluster workflows after delete", len(list), 0)
	})
}

func TestCIWorkflow(t *testing.T) {
	each(t, func(t *testing.T, _, ns string) {
		c := s.CIWOrkflow()
		mk := func(name string, created time.Time, phase string) model.PublishDataCi {
			wf := model.Workflow{}
			wf.Name = name
			wf.Namespace = ns
			wf.CreationTimestamp = metav1.NewTime(created)
			wf.Status.Phase = model.NodePhase(phase)
			return model.PublishDataCi{
				Name: name, Namespace: ns, Workflow: wf,
				CIRequest: &model.CIRequest{Name: name, Author: "dev", RepositoryImage: model.RepositoryImage{Name: "repo", Tag: name}},
				Pipeline: model.CIPipeline{
					Name: name, Namespace: ns, Status: phase,
					CreationTime:   metav1.NewTime(created),
					CompletionTime: metav1.NewTime(created.Add(time.Minute)),
				},
			}
		}
		wf1, wf2 := ns+"-wf1", ns+"-wf2"
		d1 := mk(wf1, now().Add(-2*time.Hour), "Succeeded")
		noErr(t, "store wf1", c.StoreWorkflow(d1))
		noErr(t, "store wf2", c.StoreWorkflow(mk(wf2, now().Add(-1*time.Hour), "Succeeded")))

		w, err := c.GetWorkflow(wf1)
		noErr(t, "get wf1", err)
		if fmt.Sprint(w["name"]) != wf1 {
			t.Errorf("GetWorkflow name: got %v", w["name"])
		}
		list, err := c.GetWorkflowDetail(ns, 0, 10)
		noErr(t, "detail", err)
		wantLen(t, "workflows", len(list), 2)

		latest, err := c.GetLatestWorkflow(ns)
		noErr(t, "latest", err)
		if latest == nil || latest.Pipeline == nil || latest.Pipeline.Name != wf2 {
			t.Errorf("GetLatestWorkflow: want %s, got %+v", wf2, latest)
		}

		day := 24 * time.Hour
		count, err := c.GetWorkflowCount(ns, now().Add(-day).Format("2006-01-02"), now().Add(day).Format("2006-01-02"))
		noErr(t, "count", err)
		wantLen(t, "GetWorkflowCount", count, 2)

		imgs, err := c.GetBuildImages(ns, 0, 10)
		noErr(t, "images", err)
		wantLen(t, "build images (Succeeded)", len(imgs), 2)

		for _, line := range []string{"step 1", "step 2"} {
			noErr(t, "pod data", c.StorePodData(model.PodLogsData{Namespace: ns, Name: wf1, Log: model.LogModel{Log: line, LogSteps: model.LogSteps{Type: "build", Step: 1}}}))
		}
		lg, err := c.GetWorkflowLog(wf1)
		noErr(t, "workflow log", err)
		if logs, ok := lookup(lg, "logs"); ok {
			n := 0
			switch l := logs.(type) {
			case []interface{}:
				n = len(l)
			case primitive.A:
				n = len(l)
			}
			wantLen(t, "workflow log lines", n, 2)
		} else {
			t.Errorf("workflow log has no logs field: %v", lg)
		}

		d1.Workflow.Status.Phase = "Failed"
		noErr(t, "update wf1", c.UpdateWorkflow(d1))
		imgs, _ = c.GetBuildImages(ns, 0, 10)
		wantLen(t, "build images after wf1 failed", len(imgs), 1)

		noErr(t, "delete wf1", c.DeleteWorkflow(ns, wf1))
		list, _ = c.GetWorkflowDetail(ns, 0, 10)
		wantLen(t, "workflows after DeleteWorkflow(wf1)", len(list), 1)

		noErr(t, "delete all", c.DeleteCIWorkflow(ns))
		list, _ = c.GetWorkflowDetail(ns, 0, 10)
		wantLen(t, "workflows after DeleteCIWorkflow", len(list), 0)

		noErr(t, "delete pod data", c.DeleteCIPodData(ns))
		if lg, err := c.GetWorkflowLog(wf1); err == nil && lg != nil {
			t.Errorf("workflow log still present after DeleteCIPodData")
		}
	})
}
