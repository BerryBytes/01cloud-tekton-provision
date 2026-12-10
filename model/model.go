package model

import (
	"encoding/json"
	"fmt"
	"time"

	store "github.com/berrybytes/01cloud-store"
	smodel "github.com/berrybytes/01cloud-store/model"
	ws "github.com/berrybytes/01cloud-tekton-provision/src/websocket"
	"github.com/sirupsen/logrus"

	pv1 "github.com/tektoncd/pipeline/pkg/apis/pipeline/v1"
	v1 "github.com/tektoncd/pipeline/pkg/client/clientset/versioned/typed/pipeline/v1"
	resourceversioned "github.com/tektoncd/pipeline/pkg/client/resource/clientset/versioned"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/discovery"
	"k8s.io/client-go/kubernetes"
)

type Pipeline struct {
	Input                *smodel.CreateClusterRequest
	ClientSet            kubernetes.Interface
	WsConn               ws.Interface
	TektonClient         v1.TektonV1Interface
	TektonResourceClient resourceversioned.Interface
	StoreClient          store.StoreInterface
	DiscoveryClient      discovery.DiscoveryInterface
	TaskPath             string
	PipelinePath         string
	PipelineRunPath      string
	ServiceAccountPath   string
}

type PublishMessage struct {
	Name           string
	Namespace      string
	Type           string
	Status         string
	HelmFileString string
}

type PieplineLogs struct {
	Name          string
	PodName       string
	TaskName      string
	ContainerName string
	CreatedAt     string
	Status        string
	StepStatus    string
	Type          string
}

type ErrorMessage struct {
	ClusterId     int       `json:"cluster_id"`
	EnvironmentId int       `json:"environment_id"`
	Code          int       `json:"code"`
	Message       string    `json:"message"`
	Source        string    `json:"source"`
	Time          time.Time `json:"time"`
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

type CurrentStatus struct {
	Task *Task
	Step *Step
}

func (c *ClusterPipeline) GetCustomPipeline(pr *pv1.PipelineRun, tasks []Task) {
	c.Status = "Pending"
	var startAt, completedAt = metav1.Now(), metav1.Time{}
	if pr.Status.StartTime != nil {
		startAt = *pr.Status.StartTime
	}
	for _, con := range pr.Status.Status.Conditions {
		c.Status = con.Reason
	}

	if pr.Status.CompletionTime != nil {
		completedAt = *pr.Status.CompletionTime
	}
	if len(pr.Status.Status.Conditions) > 0 {
		c.Message = pr.Status.Status.Conditions[0].Message
		c.Status = pr.Status.Status.Conditions[0].Reason
	}
	c.Name = pr.Spec.PipelineRef.Name
	c.Namespace = pr.Namespace
	c.CreationTime = startAt
	c.Runner = pr.Name
	c.Tasks = tasks
	c.CompletionTime = completedAt
}

func UpdatePipelineStatus(pipeline *ClusterPipeline, current *CurrentStatus) {
	for i, task := range pipeline.Tasks {
		if task.Name == current.Task.Name {
			for j, step := range task.Steps {
				if step.Name == current.Step.Name {
					pipeline.Tasks[i].Steps[j] = *current.Step
					break
				}
			}
			pipeline.Tasks[i].Status = current.Task.Status
			pipeline.Tasks[i].Name = current.Task.Name
			pipeline.Tasks[i].CompletionTime = current.Task.CompletionTime
			pipeline.Tasks[i].CreationTime = current.Task.CreationTime
			break
		}
	}
}

func (t *Task) GetCurrentTaskState(s pv1.TaskRunStatus, name string) {
	t.Name = name
	t.CreationTime = metav1.Now()
	t.Status = "Pending"
	for _, condition := range s.Conditions {
		t.Status = condition.Reason
	}
	if s.StartTime != nil {
		t.CreationTime = *s.StartTime
	}
	if s.CompletionTime != nil {
		t.CompletionTime = *s.CompletionTime
	}
	logrus.Debugf("Task Current State :: %v", t)
}

func (s *Step) GetCurrentStepState(cs pv1.StepState) {
	s.Name = cs.Name
	s.CreationTime = metav1.Now()
	switch {
	case cs.Waiting != nil:
		s.Status = "Pending"
	case cs.Running != nil:
		s.Status = "Running"
	case cs.Terminated != nil:
		s.Status = getTerminatedReason(cs.Terminated)
		s.CreationTime = cs.Terminated.StartedAt
		s.CompletionTime = cs.Terminated.FinishedAt
	default:
		s.Status = "Unknown"
	}
	logrus.Debugf("Step Current State :: %v", s)
}

func getTerminatedReason(cst *corev1.ContainerStateTerminated) string {
	if cst.Reason == "Completed" {
		return "Succeeded"
	} else {
		return "Failed"
	}
}

func (c *Step) GetStepSlotTime(cst corev1.ContainerState) {
	if cst.Terminated != nil {
		c.CompletionTime = cst.Terminated.FinishedAt
		c.CreationTime = cst.Terminated.StartedAt
	}
}

func IsTimeEmpty(t metav1.Time) bool {
	return t.IsZero()
}

func (p *ClusterPipeline) GetClusterPipeline() (result *smodel.ClusterPipeline) {
	_ = ConvertType(p, &result)
	return
}

func ConvertType(input, output interface{}) error {
	b, err := json.Marshal(input)
	if err != nil {
		fmt.Println("json convert error :: ", err)
		return err
	}
	err = json.Unmarshal(b, output)
	if err != nil {
		fmt.Println("json unmarshal error :: ", err)
		return err
	}
	return nil
}
