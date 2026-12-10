package cluster_package

import (
	"os"

	tekton "github.com/berrybytes/01cloud-tekton-provision/src/tekton"
	"github.com/sirupsen/logrus"
	v1 "github.com/tektoncd/pipeline/pkg/apis/pipeline/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/serializer"
	"k8s.io/client-go/scale/scheme"
)

// This file is responsible for fetch pipeline-run crd
func (plController *TektonCrd) CreatePackagePipelineRun() (*v1.PipelineRun, error) {
	sch := runtime.NewScheme()
	_ = scheme.AddToScheme(sch)
	_ = v1.AddToScheme(sch)
	decode := serializer.NewCodecFactory(sch).UniversalDeserializer().Decode
	yamlInput := os.Getenv("TEKTON_FILE_PATH") + "/package-pipeline-run.yaml"
	stream, err := os.ReadFile(yamlInput)
	if err != nil {
		logrus.Error("error occur on read file :: ", err)
		return nil, err
	}
	obj, gKV, err := decode(stream, nil, nil)
	if err != nil {
		return nil, err
	}
	if gKV.Kind == "PipelineRun" {
		pl := obj.(*v1.PipelineRun)
		pl.Spec.PipelineRef.Name = plController.Input.Namespace
		pr, err := tekton.CreatePipelineRun(pl, &plController.Pipeline)
		if err != nil {
			logrus.Infof("error occur on create %v pipeline run. ", err)
			return nil, err
		}
		logrus.Infof("successfully created %s pipelinerun. ", pr.Name)
		return pr, nil
	}
	return nil, err
}
