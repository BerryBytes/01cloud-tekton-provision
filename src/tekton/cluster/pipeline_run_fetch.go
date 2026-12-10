package cluster

import (
	"os"

	tekton "github.com/berrybytes/01cloud-tekton-provision/src/tekton"
	"github.com/sirupsen/logrus"
	v1 "github.com/tektoncd/pipeline/pkg/apis/pipeline/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/serializer"
	"k8s.io/client-go/scale/scheme"
)

// This method is responsible for fetch pipeline-run crd and create pipeline run crd.
func (plController *TektonCrd) CreateClusterInitPipelineRun() (*v1.PipelineRun, error) {
	sch := runtime.NewScheme()
	_ = scheme.AddToScheme(sch)
	_ = v1.AddToScheme(sch)
	decode := serializer.NewCodecFactory(sch).UniversalDeserializer().Decode
	stream, err := os.ReadFile(plController.Pipeline.PipelineRunPath)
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
		pipelineRun, err := tekton.CreatePipelineRun(pl, &plController.Pipeline)
		if err != nil {
			logrus.Infof("error occur on create %s pipeline run.", err)
			return nil, err
		}
		return pipelineRun, nil
	}
	return nil, err
}

func (plController *TektonCrd) CreateClusterApplyPipelineRun() (*v1.PipelineRun, error) {
	sch := runtime.NewScheme()
	_ = scheme.AddToScheme(sch)
	_ = v1.AddToScheme(sch)
	decode := serializer.NewCodecFactory(sch).UniversalDeserializer().Decode
	stream, err := os.ReadFile(plController.Pipeline.PipelineRunPath)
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
		pipelineRun, err := tekton.CreatePipelineRun(pl, &plController.Pipeline)
		if err != nil {
			logrus.Infof("error occur on create %s pipeline run.", err)
			return nil, err
		}
		return pipelineRun, nil
	}
	return nil, err
}

func (plController *TektonCrd) CreatePipelineRun() (*v1.PipelineRun, error) {
	sch := runtime.NewScheme()
	_ = scheme.AddToScheme(sch)
	_ = v1.AddToScheme(sch)
	decode := serializer.NewCodecFactory(sch).UniversalDeserializer().Decode
	stream, err := os.ReadFile(plController.Pipeline.PipelineRunPath)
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
		pipelineRun, err := tekton.CreatePipelineRun(pl, &plController.Pipeline)
		if err != nil {
			logrus.Infof("error occur on create %s pipeline run.", err)
			return nil, err
		}
		return pipelineRun, nil
	}
	return nil, err
}

func (plController *TektonCrd) CreateClusterDestroyPipelineRun() (*v1.PipelineRun, error) {
	sch := runtime.NewScheme()
	_ = scheme.AddToScheme(sch)
	_ = v1.AddToScheme(sch)
	decode := serializer.NewCodecFactory(sch).UniversalDeserializer().Decode
	stream, err := os.ReadFile(plController.Pipeline.PipelineRunPath)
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
		pipelineRun, err := tekton.CreatePipelineRun(pl, &plController.Pipeline)
		if err != nil {
			logrus.Infof("error occur on create %s pipeline run.", err)
			return nil, err
		}
		return pipelineRun, nil
	}
	return nil, err
}
