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

func (plController *TektonCrd) CreateClusterInitPipeline() (*v1.Pipeline, error) {
	sch := runtime.NewScheme()
	_ = scheme.AddToScheme(sch)
	_ = v1.AddToScheme(sch)
	decode := serializer.NewCodecFactory(sch).UniversalDeserializer().Decode
	stream, err := os.ReadFile(plController.Pipeline.PipelinePath)
	if err != nil {
		logrus.Error("error occur on read file :: ", err)
		return nil, err
	}
	obj, gKV, err := decode(stream, nil, nil)
	if err != nil {
		return nil, err
	}
	if gKV.Kind == "Pipeline" {
		p := obj.(*v1.Pipeline)
		pl, err := plController.initClusterPipeline(p)
		if err != nil {
			return nil, err
		}
		pipeline, err := tekton.ApplyPipeline(pl, &plController.Pipeline)
		if err != nil {
			return nil, err
		}
		return pipeline, nil
	}
	return nil, err
}

func (plController *TektonCrd) CreateClusterApplyPipeline() (*v1.Pipeline, error) {
	sch := runtime.NewScheme()
	_ = scheme.AddToScheme(sch)
	_ = v1.AddToScheme(sch)
	decode := serializer.NewCodecFactory(sch).UniversalDeserializer().Decode
	stream, err := os.ReadFile(plController.Pipeline.PipelinePath)
	if err != nil {
		logrus.Error("error occur on read file :: ", err)
		return nil, err
	}
	obj, gKV, err := decode(stream, nil, nil)
	if err != nil {
		return nil, err
	}
	if gKV.Kind == "Pipeline" {
		p := obj.(*v1.Pipeline)
		pl, err := plController.initClusterPipeline(p)
		if err != nil {
			return nil, err
		}
		pipeline, err := tekton.ApplyPipeline(pl, &plController.Pipeline)
		if err != nil {
			return nil, err
		}
		return pipeline, nil
	}
	return nil, err
}

func (plController *TektonCrd) CreateVClusterApplyPipeline() (*v1.Pipeline, error) {
	sch := runtime.NewScheme()
	_ = scheme.AddToScheme(sch)
	_ = v1.AddToScheme(sch)
	decode := serializer.NewCodecFactory(sch).UniversalDeserializer().Decode
	stream, err := os.ReadFile(plController.Pipeline.PipelinePath)
	if err != nil {
		logrus.Error("error occur on read file :: ", err)
		return nil, err
	}
	obj, gKV, err := decode(stream, nil, nil)
	if err != nil {
		return nil, err
	}
	if gKV.Kind == "Pipeline" {
		p := obj.(*v1.Pipeline)
		pl, err := plController.initVClusterPipeline(p)
		if err != nil {
			return nil, err
		}
		pipeline, err := tekton.ApplyPipeline(pl, &plController.Pipeline)
		if err != nil {
			return nil, err
		}
		return pipeline, nil
	}
	return nil, err
}

func (plController *TektonCrd) CreateClusterDestroyPipeline() (*v1.Pipeline, error) {
	sch := runtime.NewScheme()
	_ = scheme.AddToScheme(sch)
	_ = v1.AddToScheme(sch)
	decode := serializer.NewCodecFactory(sch).UniversalDeserializer().Decode
	stream, err := os.ReadFile(plController.Pipeline.PipelinePath)
	if err != nil {
		logrus.Error("error occur on read file :: ", err)
		return nil, err
	}
	obj, gKV, err := decode(stream, nil, nil)
	if err != nil {
		return nil, err
	}
	if gKV.Kind == "Pipeline" {
		p := obj.(*v1.Pipeline)
		pl, err := plController.initClusterPipeline(p)
		if err != nil {
			return nil, err
		}
		pipeline, err := tekton.ApplyPipeline(pl, &plController.Pipeline)
		if err != nil {
			return nil, err
		}
		return pipeline, nil
	}
	return nil, err
}
