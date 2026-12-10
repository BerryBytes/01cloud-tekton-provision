package connection_handler

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	store "github.com/berrybytes/01cloud-store"
	smodel "github.com/berrybytes/01cloud-store/model"
	"github.com/berrybytes/01cloud-tekton-provision/model"

	"github.com/berrybytes/01cloud-tekton-provision/src/constants"
	"github.com/berrybytes/01cloud-tekton-provision/src/helper"
	"github.com/berrybytes/01cloud-tekton-provision/src/tekton"
	ws "github.com/berrybytes/01cloud-tekton-provision/src/websocket"
	log "github.com/sirupsen/logrus"
	"github.com/tektoncd/pipeline/pkg/client/clientset/versioned"
	resourceversioned "github.com/tektoncd/pipeline/pkg/client/resource/clientset/versioned"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/discovery"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"
)

type Interface interface {
	CreatePipeline()
	CreaeVCluster()
}

type PipelineController struct {
	model.Pipeline
	MessageBroker *helper.Queue
}

func New(data interface{}) (*PipelineController, error) {
	input := smodel.CreateClusterRequest{}
	dat := data.([]byte)
	err := json.Unmarshal(dat, &input)
	if err != nil {
		log.Error(err)
		return nil, err
	}
	pl := &PipelineController{
		Pipeline: model.Pipeline{
			Input: &input,
		},
	}
	pl.StoreClient = store.NewStore()
	pl.MessageBroker = helper.NewQueue()
	pl.Pipeline.WsConn = ws.New(input.ID)
	taskPath, pipelinePath, pipelineRunPath := helper.TektonFileHelper(pl.Input.Type)
	pl.TaskPath = taskPath
	pl.PipelinePath = pipelinePath
	pl.PipelineRunPath = pipelineRunPath
	pl.ServiceAccountPath = os.Getenv("TEKTON_FILE_PATH") + "/service-account.json"
	err = pl.GetConfig()
	return pl, err
}

func ValidateConfig(configData interface{}) {
	input := smodel.CreateClusterRequest{}
	dat := configData.([]byte)
	err := json.Unmarshal(dat, &input)
	if err != nil {
		log.Error(err)
		return
	}
	wf := &PipelineController{
		Pipeline: model.Pipeline{
			Input: &input,
		},
	}
	wf.Pipeline.WsConn = ws.New(input.ID)
	ctx := context.Background()
	globalCtx, globalCancel := context.WithCancel(ctx)
	defer wf.Pipeline.WsConn.Destroy()
	defer globalCancel()
	valid := false
	_, clientSet, err := wf.InitCluster()
	if err == nil {
		_, err := clientSet.CoreV1().Nodes().List(globalCtx, metav1.ListOptions{})
		if err == nil {
			valid = true
		}
	}
	mp := &map[string]interface{}{
		"Type":  "validate-config",
		"Valid": valid,
	}
	data, err := json.Marshal(mp)
	if err != nil {
		log.Error(err)
		return
	}
	wf.Pipeline.WsConn.WriteMessage(input.ID, data)
}

// GetConfig create the kubernetes connection and return the clients
func (plController *PipelineController) GetConfig() error {
	// connecting the cluster
	config, clientSet, err := plController.InitCluster()
	if err != nil {
		return err
	}
	tektonClient, err := versioned.NewForConfig(config)
	if err != nil {
		log.Error("error creating tekton client ::", err)
		return err
	}
	tektonResourceClient, err := resourceversioned.NewForConfig(config)
	if err != nil {
		log.Error("error creating tekton resource client ::", err)
		return err
	}
	var discoveryConfig *rest.Config
	if plController.Input.KubeConfigString == "" {
		discoveryConfig, err = clientcmd.BuildConfigFromFlags("", "")
		if err != nil {
			return err
		}
	} else {
		c, err := clientcmd.NewClientConfigFromBytes([]byte(plController.Input.KubeConfigString))
		if err != nil {
			return err
		}
		discoveryConfig, err = c.ClientConfig()
		if err != nil {
			return err
		}
	}
	discoveryClient, err := discovery.NewDiscoveryClientForConfig(discoveryConfig)
	if err != nil {
		log.Error("error creating discovery client ::", err)
		return err
	}
	plController.DiscoveryClient = discoveryClient
	plController.ClientSet = clientSet
	plController.TektonClient = tektonClient.TektonV1()
	plController.TektonResourceClient = tektonResourceClient
	return nil
}

// CreatePipeline create the pipeline for the create cluster
// returns the string which have success or failure message
func (plController *PipelineController) CreatePipeline() {
	var startAt, completedAt = metav1.Now(), metav1.Time{}
	log.Info("starting create cluster pipeline :: ", plController.Input)
	// creating the context
	ctx := context.Background()
	globalCtx, globalCancel := context.WithCancel(ctx)
	defer globalCancel()
	defer plController.Pipeline.WsConn.Destroy()

	namespace := plController.Pipeline.Input.Namespace
	err := plController.CreateNamespace(globalCtx, namespace)
	if err != nil {
		_ = plController.SendErrorMessage(constants.ERROR_CREATE_NAMESPACE, err.Error())
		log.Errorf("unable to create create %s namespace :: %v", namespace, err)
		return
	}
	if plController.Pipeline.Input.Type == "cluster-destroy" {
		err := DeleteLBTypeService(plController.Pipeline.Input.KubeConfigString)
		if err != nil {
			_ = plController.SendErrorMessage(constants.ERROR_DELETE_LB_TYPE_SERVICE, err.Error())
		}
	}
	if !strings.HasPrefix(plController.Pipeline.Input.Type, "package") {
		err = plController.CreateGcsSecret(globalCtx)
		if err != nil {
			log.Errorln(err)
			_ = plController.SendErrorMessage(constants.ERROR_CREATE_GCS_SECRET, err.Error())
			return
		}
	}
	err = plController.CreateResource(ctx)
	if err != nil {
		log.Errorln("Error occured on create pipeline :: ", err)
		_ = plController.SendErrorMessage(constants.ERROR_CREATE_PIPELINE_RESOURCES, err.Error())
		return
	}
	pipeline, err := plController.CreateClusterPipeline()
	if err != nil {
		log.Error("Error occured on create pipeline :: ", err)
		return
	}
	defer func() {
		_ = tekton.DeletePipelineRun(&plController.Pipeline, pipeline.Name)
	}()
	status, msg := "pending", ""
	if len(pipeline.Status.Status.Conditions) > 0 {
		log.Info("Pipeline Status ::  ", pipeline.Status.Status.Conditions[0].Reason)
		msg = pipeline.Status.Status.Conditions[0].Message
		status = pipeline.Status.Status.Conditions[0].Reason
	}
	if pipeline.Status.StartTime != nil {
		startAt = *pipeline.Status.StartTime
	}
	if pipeline.Status.CompletionTime != nil {
		completedAt = *pipeline.Status.CompletionTime
	}
	clusterPipeline := plController.GetClusterPipeline(ctx, pipeline)
	log.Info("Pipeline Data :: ", clusterPipeline)
	log.Info("Mongo Pipeline Data :: ", clusterPipeline.GetClusterPipeline())
	data := smodel.PublishData{
		Workflow: smodel.Workflow{
			TypeMeta:   pipeline.TypeMeta,
			ObjectMeta: pipeline.ObjectMeta,
			Status: smodel.WorkflowStatus{
				Phase:      smodel.NodePhase(status),
				StartedAt:  startAt,
				FinishedAt: completedAt,
				Message:    msg,
			},
		},
		CIRequest: plController.Pipeline.Input,
		Name:      pipeline.Name,
		Namespace: plController.Input.Namespace,
		Type:      plController.Input.Type,
		Pipeline:  clusterPipeline.GetClusterPipeline(),
	}
	plController.StoreClient.ClusterWOrkflow().StoreWorkflow(data)
	err = plController.MessageBroker.GetQueue().Publish("create-cluster-status", model.PublishMessage{
		Name:      pipeline.Name,
		Namespace: plController.Input.Namespace,
		Type:      plController.Input.Type,
		Status:    string(status),
	})
	if err != nil {
		log.Error(err)
	}
	err = plController.WatchWorkflow(ctx)
	if err != nil {
		_ = plController.SendErrorMessage(constants.ERROR_WATCH_WORKFLOW, err.Error())
		time.Sleep(time.Minute)
		return
	}
	_ = plController.SendErrorMessage(0, "success")
	time.Sleep(time.Second * 15)
	log.Info("Successfully completed")
}

func DeleteLBTypeService(kcPath string) error {
	if _, err := os.Stat(kcPath); err != nil {
		return fmt.Errorf("cluster config not exits. %s", kcPath)
	}
	config, err := clientcmd.BuildConfigFromFlags("", kcPath)
	if err != nil {
		log.Error("error occurs building config flags :: ", err)
		return err
	}
	clientset, err := kubernetes.NewForConfig(config)
	if err != nil {
		log.Error("error occurs createing new config :: ", err)
		return err
	}
	globalCtx, cancel := context.WithCancel(context.Background())
	defer cancel()
	service, err := clientset.CoreV1().Services("").List(globalCtx, metav1.ListOptions{})
	if err != nil {
		log.Error("error occurs while listing service :: ", err)
		return err
	}
	for _, d := range service.Items {
		if d.Spec.Type == "LoadBalancer" {
			err = clientset.CoreV1().Services(d.Namespace).Delete(globalCtx, d.Name, metav1.DeleteOptions{})
			if err != nil {
				log.Error("error occurs while deleting lb type service :: ", err)
				return err
			}
		}
	}
	return nil
}

// CreatePipeline create the pipeline for the create cluster
// returns the string which have success or failure message
func (plController *PipelineController) CreaeVCluster() {
	log.Info("starting create vCluster pipeline :: ", plController.Input)
	// creating the context
	ctx := context.Background()
	globalCtx, globalCancel := context.WithCancel(ctx)
	defer globalCancel()
	defer plController.Pipeline.WsConn.Destroy()
	log.Info(plController.Input.ConfigPath)
	namespace := plController.Pipeline.Input.Namespace
	err := plController.CreateNamespace(globalCtx, namespace)
	if err != nil {
		_ = plController.SendErrorMessage(constants.ERROR_CREATE_NAMESPACE, err.Error())
		log.Errorf("unable to create create %s namespace :: %v", namespace, err)
		return
	}
	pipeline, err := plController.CreateClusterPipeline()
	if err != nil {
		log.Error("Error occured on create pipeline :: ", err)
		return
	}

	defer func() {
		_ = tekton.DeletePipelineRun(&plController.Pipeline, pipeline.Name)
	}()

	clusterPipeline := plController.GetClusterPipeline(ctx, pipeline)
	data := smodel.PublishData{
		CIRequest: plController.Pipeline.Input,
		Name:      pipeline.Name,
		Namespace: plController.Input.Namespace,
		Type:      plController.Input.Type,
		Pipeline:  clusterPipeline.GetClusterPipeline(),
	}

	plController.StoreClient.ClusterWOrkflow().StoreWorkflow(data)
	err = plController.MessageBroker.GetQueue().Publish("create-cluster-status", model.PublishMessage{
		Name:      pipeline.Name,
		Namespace: plController.Input.Namespace,
		Type:      plController.Input.Type,
		Status:    data.Pipeline.Status,
	})
	if err != nil {
		log.Error(err)
	}
	err = plController.WatchWorkflow(ctx)
	if err != nil {
		_ = plController.SendErrorMessage(constants.ERROR_WATCH_WORKFLOW, err.Error())
		time.Sleep(time.Minute)
		return
	}
	_ = plController.SendErrorMessage(0, "success")
	time.Sleep(time.Second * 15)
	log.Info("Successfully completed")
}
