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

func (plController *TektonCrd) CreateInitClusterTask() (*v1.Task, error) {
	sch := runtime.NewScheme()
	_ = scheme.AddToScheme(sch)
	_ = v1.AddToScheme(sch)
	decode := serializer.NewCodecFactory(sch).UniversalDeserializer().Decode
	stream, err := os.ReadFile(plController.Pipeline.TaskPath)
	if err != nil {
		logrus.Error("error occur on read file :: ", err)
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
			logrus.Error("error occur create cluster init task :: ", err)
			return nil, err
		}
		return task, nil
	}
	return nil, err
}

func (plController *TektonCrd) CreateClusterApplyTask() (*v1.Task, error) {
	sch := runtime.NewScheme()
	_ = scheme.AddToScheme(sch)
	_ = v1.AddToScheme(sch)
	decode := serializer.NewCodecFactory(sch).UniversalDeserializer().Decode
	stream, err := os.ReadFile(plController.Pipeline.TaskPath)
	if err != nil {
		logrus.Error("error occur on read file :: ", err)
		return nil, err
	}
	obj, gKV, err := decode(stream, nil, nil)
	if err != nil {
		return nil, err
	}
	if gKV.Kind == "Task" {
		task := obj.(*v1.Task)
		taskData, err := tekton.ApplyTask(task, &plController.Pipeline)
		if err != nil {
			return nil, err
		}
		return taskData, nil
	}
	return nil, err
}

func (plController *TektonCrd) CreateClusterDestroyTask() (*v1.Task, error) {
	sch := runtime.NewScheme()
	_ = scheme.AddToScheme(sch)
	_ = v1.AddToScheme(sch)
	decode := serializer.NewCodecFactory(sch).UniversalDeserializer().Decode
	stream, err := os.ReadFile(plController.Pipeline.TaskPath)
	if err != nil {
		logrus.Error("error occur on read file :: ", err)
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
			logrus.Error("error occur create cluster destroy task :: ", err)
			return nil, err
		}
		return task, nil
	}
	return nil, err
}

func (plController *TektonCrd) CreateVClusterProvisionTask() (*v1.Task, error) {
	sch := runtime.NewScheme()
	_ = scheme.AddToScheme(sch)
	_ = v1.AddToScheme(sch)
	decode := serializer.NewCodecFactory(sch).UniversalDeserializer().Decode
	stream, err := os.ReadFile(plController.Pipeline.TaskPath)
	if err != nil {
		logrus.Error("error occur on read file :: ", err)
		return nil, err
	}
	obj, gKV, err := decode(stream, nil, nil)
	if err != nil {
		return nil, err
	}
	if gKV.Kind == "Task" {
		task := obj.(*v1.Task)
		taskData, err := tekton.ApplyTask(task, &plController.Pipeline)
		if err != nil {
			return nil, err
		}
		return taskData, nil
	}
	return nil, err
}
