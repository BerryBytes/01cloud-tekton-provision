package cluster

import (
	"github.com/berrybytes/01cloud-tekton-provision/model"
	"github.com/sirupsen/logrus"
	v1 "github.com/tektoncd/pipeline/pkg/apis/pipeline/v1"
)

type TektonCrd struct {
	model.Pipeline
}

type TektonInterface interface {
	CreateClusterPlan() (*v1.PipelineRun, error)
	CreateClusterApply() (*v1.PipelineRun, error)
	CreateClusterDestroy() (*v1.PipelineRun, error)
	VClusterProvision() (*v1.PipelineRun, error)
}

func NewTektonCrd(crd model.Pipeline) TektonInterface {
	return &TektonCrd{crd}
}

func (tkn *TektonCrd) CreateClusterPlan() (*v1.PipelineRun, error) {
	_, err := tkn.CreateInitClusterTask()
	if err != nil {
		logrus.Errorf("unable to create init cluster task ::  %v", err)
		return nil, err
	}
	_, err = tkn.CreateClusterInitPipeline()
	if err != nil {
		logrus.Errorf("unable to create init cluster pipeline ::  %v", err)
		return nil, err
	}
	pipelineRun, err := tkn.CreateClusterInitPipelineRun()
	if err != nil {
		logrus.Errorf("unable to create init cluster pipeline run ::  %v", err)
		return nil, err
	}
	return pipelineRun, nil
}

func (tkn *TektonCrd) CreateClusterApply() (*v1.PipelineRun, error) {
	_, err := tkn.CreateClusterApplyTask()
	if err != nil {
		logrus.Errorf("unable to create apply cluster task ::  %v", err)
		return nil, err
	}
	_, err = tkn.CreateClusterApplyPipeline()
	if err != nil {
		logrus.Errorf("unable to create apply cluster pipeline ::  %v", err)
		return nil, err
	}
	pipelineRun, err := tkn.CreateClusterApplyPipelineRun()
	if err != nil {
		logrus.Errorf("unable to create apply cluster pipeline run ::  %v", err)
		return nil, err
	}
	return pipelineRun, nil
}

func (tkn *TektonCrd) CreateClusterDestroy() (*v1.PipelineRun, error) {
	_, err := tkn.CreateClusterDestroyTask()
	if err != nil {
		logrus.Errorf("unable to create destroy cluster task ::  %v", err)
		return nil, err
	}
	_, err = tkn.CreateClusterDestroyPipeline()
	if err != nil {
		logrus.Errorf("unable to create destroy cluster pipeline ::  %v", err)
		return nil, err
	}
	pipelineRun, err := tkn.CreateClusterDestroyPipelineRun()
	if err != nil {
		logrus.Errorf("unable to create destroy cluster pipeline run ::  %v", err)
		return nil, err
	}
	return pipelineRun, nil
}

func (tkn *TektonCrd) VClusterProvision() (*v1.PipelineRun, error) {
	_, err := tkn.CreateClusterApplyTask()
	if err != nil {
		logrus.Errorf("unable to create vcluster task ::  %v", err)
		return nil, err
	}
	_, err = tkn.CreateVClusterApplyPipeline()
	if err != nil {
		logrus.Errorf("unable to create vcluster pipeline ::  %v", err)
		return nil, err
	}
	pipelineRun, err := tkn.CreatePipelineRun()
	if err != nil {
		logrus.Errorf("unable to create  vcluster pipeline run ::  %v", err)
		return nil, err
	}
	return pipelineRun, nil
}
