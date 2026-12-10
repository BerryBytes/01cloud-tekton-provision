package cluster_package

import (
	"github.com/berrybytes/01cloud-tekton-provision/model"
	log "github.com/sirupsen/logrus"
	v1 "github.com/tektoncd/pipeline/pkg/apis/pipeline/v1"
)

type TektonCrd struct {
	model.Pipeline
}

type TektonInterface interface {
	CreatePackageInstall() (*v1.PipelineRun, error)
	CreatePackageUninstall() (*v1.PipelineRun, error)
	CreatePackageUpdate() (*v1.PipelineRun, error)
}

func NewPackageTektonCrd(crd model.Pipeline) TektonInterface {
	return &TektonCrd{crd}
}

func (tkn *TektonCrd) CreatePackageInstall() (*v1.PipelineRun, error) {
	_, err := tkn.CreatePackageInstallTask()
	if err != nil {
		log.Error("error occurs on creating package install task ", err)
		return nil, err
	}
	_, err = tkn.CreatePackagePipeline()
	if err != nil {
		log.Error("error occurs on create pipeline for install packake", err)
		return nil, err
	}
	pr, err := tkn.CreatePackagePipelineRun()
	if err != nil {
		log.Error("error occurs on create pipeline-run for install packake", err)
		return nil, err
	}
	return pr, nil
}

func (tkn *TektonCrd) CreatePackageUninstall() (*v1.PipelineRun, error) {
	_, err := tkn.CreatePackageUnInstallTask()
	if err != nil {
		log.Error("error occurs on creating package uninstall task ", err)
		return nil, err
	}
	_, err = tkn.CreatePackagePipeline()
	if err != nil {
		log.Error("error occurs on create pipeline for uninstall package", err)
		return nil, err
	}
	pr, err := tkn.CreatePackagePipelineRun()
	if err != nil {
		log.Error("error occurs on create pipeline-run for uninstall packake", err)
		return nil, err
	}
	return pr, nil
}

func (tkn *TektonCrd) CreatePackageUpdate() (*v1.PipelineRun, error) {
	_, err := tkn.CreatePackageUpdateTask()
	if err != nil {
		log.Error("error occurs on creating package update task ", err)
		return nil, err
	}
	_, err = tkn.CreatePackagePipeline()
	if err != nil {
		log.Error("error occurs on create pipeline for update packake", err)
		return nil, err
	}
	pr, err := tkn.CreatePackagePipelineRun()
	if err != nil {
		log.Error("error occurs on create pipeline-run for update packake", err)
		return nil, err
	}
	return pr, nil
}
