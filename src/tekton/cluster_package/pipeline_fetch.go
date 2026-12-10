package cluster_package

import (
	"os"

	tekton "github.com/berrybytes/01cloud-tekton-provision/src/tekton"
	log "github.com/sirupsen/logrus"
	v1 "github.com/tektoncd/pipeline/pkg/apis/pipeline/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/serializer"
	"k8s.io/client-go/scale/scheme"
)

func (plController *TektonCrd) CreatePackagePipeline() (*v1.Pipeline, error) {
	sch := runtime.NewScheme()
	_ = scheme.AddToScheme(sch)
	_ = v1.AddToScheme(sch)
	decode := serializer.NewCodecFactory(sch).UniversalDeserializer().Decode
	yamlInput := os.Getenv("TEKTON_FILE_PATH") + "/package-pipeline.yaml"
	stream, err := os.ReadFile(yamlInput)
	if err != nil {
		log.Error("error occur on read file :: ", err)
		return nil, err
	}
	obj, gKV, err := decode(stream, nil, nil)
	if err != nil {
		return nil, err
	}
	if gKV.Kind == "Pipeline" {
		pl := obj.(*v1.Pipeline)
		pl.Name = plController.Input.Namespace
		pl.Spec.Tasks, err = plController.GetPackagePipelineTasks()
		if err != nil {
			log.Info("error occur on get pipeline task.", err)
			return nil, err
		}
		pipeline, err := tekton.ApplyPipeline(pl, &plController.Pipeline)
		if err != nil {
			log.Infof("error occur on create %f pipeline. ", err)
			return nil, err
		}
		log.Infof("successfully created %s pipeline. ", pipeline.Name)
		return pipeline, nil
	}
	return nil, err
}

func (plController *TektonCrd) GetPackagePipelineTasks() ([]v1.PipelineTask, error) {
	pipelineTasks := []v1.PipelineTask{}
	switch plController.Input.Type {
	case "package-install":
		buildPushTask, err := plController.GetPackageInstallTask()
		if err != nil {
			return nil, err
		}
		pipelineTasks = append(pipelineTasks, *buildPushTask)
	case "package-uninstall":
		buildPushTask, err := plController.GetPackageUnInstallTask()
		if err != nil {
			return nil, err
		}
		pipelineTasks = append(pipelineTasks, *buildPushTask)
	case "package-update":
		buildPushTask, err := plController.GetPackageUpdateTask()
		if err != nil {
			return nil, err
		}
		pipelineTasks = append(pipelineTasks, *buildPushTask)
	}
	return pipelineTasks, nil
}
