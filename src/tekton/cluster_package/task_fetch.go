package cluster_package

import (
	"fmt"
	"io"
	"net/http"
	"os"

	"github.com/berrybytes/01cloud-tekton-provision/src/helper"
	tekton "github.com/berrybytes/01cloud-tekton-provision/src/tekton"
	log "github.com/sirupsen/logrus"
	v1 "github.com/tektoncd/pipeline/pkg/apis/pipeline/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/serializer"
	"k8s.io/client-go/scale/scheme"
)

func (plController *TektonCrd) CreatePackageInstallTask() (*v1.Task, error) {
	sch := runtime.NewScheme()
	_ = scheme.AddToScheme(sch)
	_ = v1.AddToScheme(sch)
	decode := serializer.NewCodecFactory(sch).UniversalDeserializer().Decode
	stream, err := os.ReadFile(os.Getenv("TEKTON_FILE_PATH") + "/package-install.yaml")
	if err != nil {
		log.Error("error occur on read file :: ", err)
		return nil, err
	}
	obj, gKV, err := decode(stream, nil, nil)
	if err != nil {
		return nil, err
	}
	if gKV.Kind == "Task" {
		task := obj.(*v1.Task)
		task, err := tekton.ApplyTask(task, &plController.Pipeline)
		if err != nil {
			log.Error("error occur creating install package task :: ", err)
			return nil, err
		}
		log.Infof("successfully created %s task. ", task.Name)
		return task, nil
	}
	return nil, err
}

func (plController *TektonCrd) GetPackageInstallTask() (*v1.PipelineTask, error) {
	log.Debug("helmFile :: ", plController.Input.HelmFileString)
	supportedClusterVer := helper.GetSupportedClusterVersion(plController.DiscoveryClient)
	helmFile, basePath, err := helper.GetHelmFileWithClusterVersion(plController.Input.HelmFileString, supportedClusterVer)
	if err != nil {
		return nil, err
	}
	crds := ""
	resp, err := http.Get(fmt.Sprintf("%s/crds.txt", basePath))
	if err == nil && resp.StatusCode == 200 {
		body, err := io.ReadAll(resp.Body)
		if err == nil {
			crds = string(body)
		}
	}
	log.Debug("Crds :: ", crds)
	return &v1.PipelineTask{
		Name: "package-install",
		TaskRef: &v1.TaskRef{
			Name: "package-install",
		},
		Params: []v1.Param{
			{
				Name:  "kubeconfig",
				Value: *v1.NewStructuredValues(plController.Input.KubeConfigString),
			},
			{
				Name:  "helmfile",
				Value: *v1.NewStructuredValues(helmFile),
			},
			{
				Name:  "accessKey",
				Value: *v1.NewStructuredValues(plController.Input.BucketAccessKey),
			},
			{
				Name:  "secretKey",
				Value: *v1.NewStructuredValues(plController.Input.BucketSecretKey),
			},
			{
				Name:  "region",
				Value: *v1.NewStructuredValues(plController.Input.Region),
			},
			{
				Name:  "crds",
				Value: *v1.NewStructuredValues(crds),
			},
		},
	}, nil
}

func (plController *TektonCrd) CreatePackageUnInstallTask() (*v1.Task, error) {
	sch := runtime.NewScheme()
	_ = scheme.AddToScheme(sch)
	_ = v1.AddToScheme(sch)
	decode := serializer.NewCodecFactory(sch).UniversalDeserializer().Decode
	stream, err := os.ReadFile(os.Getenv("TEKTON_FILE_PATH") + "/package-uninstall.yaml")
	if err != nil {
		log.Error("error occur on read file :: ", err)
		return nil, err
	}
	obj, gKV, err := decode(stream, nil, nil)
	if err != nil {
		return nil, err
	}
	if gKV.Kind == "Task" {
		task := obj.(*v1.Task)
		task, err := tekton.ApplyTask(task, &plController.Pipeline)
		if err != nil {
			log.Error("error occur creating uninstall package task :: ", err)
			return nil, err
		}
		log.Infof("successfully created %s task. ", task.Name)
		return task, nil
	}
	return nil, err
}

func (plController *TektonCrd) GetPackageUnInstallTask() (*v1.PipelineTask, error) {
	supportedClusterVer := helper.GetSupportedClusterVersion(plController.DiscoveryClient)
	helmFile, _, err := helper.GetHelmFileWithClusterVersion(plController.Input.HelmFileString, supportedClusterVer)
	if err != nil {
		return nil, err
	}
	return &v1.PipelineTask{
		Name: "package-uninstall",
		TaskRef: &v1.TaskRef{
			Name: "package-uninstall",
		},
		Params: []v1.Param{
			{
				Name:  "kubeconfig",
				Value: *v1.NewStructuredValues(plController.Input.KubeConfigString),
			},
			{
				Name:  "helmfile",
				Value: *v1.NewStructuredValues(helmFile),
			},
			{
				Name:  "accessKey",
				Value: *v1.NewStructuredValues(plController.Input.BucketAccessKey),
			},
			{
				Name:  "secretKey",
				Value: *v1.NewStructuredValues(plController.Input.BucketSecretKey),
			},
			{
				Name:  "region",
				Value: *v1.NewStructuredValues(plController.Input.Region),
			},
		},
	}, nil
}

func (plController *TektonCrd) CreatePackageUpdateTask() (*v1.Task, error) {
	sch := runtime.NewScheme()
	_ = scheme.AddToScheme(sch)
	_ = v1.AddToScheme(sch)
	decode := serializer.NewCodecFactory(sch).UniversalDeserializer().Decode
	stream, err := os.ReadFile(os.Getenv("TEKTON_FILE_PATH") + "/package-update.yaml")
	if err != nil {
		log.Error("error occur on read file :: ", err)
		return nil, err
	}
	obj, gKV, err := decode(stream, nil, nil)
	if err != nil {
		return nil, err
	}
	if gKV.Kind == "Task" {
		task := obj.(*v1.Task)
		task, err := tekton.ApplyTask(task, &plController.Pipeline)
		if err != nil {
			log.Error("error occur creating update package task :: ", err)
			return nil, err
		}
		log.Infof("successfully created %s task. ", task.Name)
		return task, nil
	}
	return nil, err
}

func (plController *TektonCrd) GetPackageUpdateTask() (*v1.PipelineTask, error) {
	log.Debug("helmFile :: ", plController.Input.HelmFileString)
	supportedClusterVer := helper.GetSupportedClusterVersion(plController.DiscoveryClient)
	helmFile, basePath, err := helper.GetHelmFileWithClusterVersion(plController.Input.HelmFileString, supportedClusterVer)
	if err != nil {
		return nil, err
	}
	crds := ""
	resp, err := http.Get(fmt.Sprintf("%s/crds.txt", basePath))
	if err == nil && resp.StatusCode == 200 {
		body, err := io.ReadAll(resp.Body)
		if err == nil {
			crds = string(body)
		}
	}
	log.Debug("Crds :: ", crds)
	return &v1.PipelineTask{
		Name: "package-update",
		TaskRef: &v1.TaskRef{
			Name: "package-update",
		},
		Params: []v1.Param{
			{
				Name:  "kubeconfig",
				Value: *v1.NewStructuredValues(plController.Input.KubeConfigString),
			},
			{
				Name:  "helmfile",
				Value: *v1.NewStructuredValues(helmFile),
			},
			{
				Name:  "accessKey",
				Value: *v1.NewStructuredValues(plController.Input.BucketAccessKey),
			},
			{
				Name:  "secretKey",
				Value: *v1.NewStructuredValues(plController.Input.BucketSecretKey),
			},
			{
				Name:  "region",
				Value: *v1.NewStructuredValues(plController.Input.Region),
			},
			{
				Name:  "crds",
				Value: *v1.NewStructuredValues(crds),
			},
		},
	}, nil
}
