package connection_handler

import (
	"errors"

	"github.com/berrybytes/01cloud-tekton-provision/src/constants"
	"github.com/berrybytes/01cloud-tekton-provision/src/tekton/cluster"
	"github.com/berrybytes/01cloud-tekton-provision/src/tekton/cluster_package"
	v1 "github.com/tektoncd/pipeline/pkg/apis/pipeline/v1"
)

func (plController *PipelineController) CreateClusterPipeline() (*v1.PipelineRun, error) {
	tknCrd := cluster.NewTektonCrd(plController.Pipeline)
	tknPkgCrd := cluster_package.NewPackageTektonCrd(plController.Pipeline)
	switch plController.Input.Type {
	case "cluster-plan":
		pipelineRun, err := tknCrd.CreateClusterPlan()
		if err != nil {
			_ = plController.SendErrorMessage(constants.ERROR_CREATE_CLUSTER_PLAN, err.Error())
			return nil, err
		}
		return pipelineRun, err
	case "cluster-apply":
		pipelineRun, err := tknCrd.CreateClusterApply()
		if err != nil {

			_ = plController.SendErrorMessage(constants.ERROR_CLUSTER_APPLY, err.Error())
			return nil, err
		}
		return pipelineRun, err
	case "cluster-destroy":
		pipelineRun, err := tknCrd.CreateClusterDestroy()
		if err != nil {
			_ = plController.SendErrorMessage(constants.ERROR_CLUSTER_DESTROY, err.Error())
			return nil, err
		}
		return pipelineRun, err
	case "vcluster-provision":
		pipelineRun, err := tknCrd.VClusterProvision()
		if err != nil {
			_ = plController.SendErrorMessage(constants.ERROR_VCLUSTER_PROVISION, err.Error())
			return nil, err
		}
		return pipelineRun, err

	case "package-install":
		pipelineRun, err := tknPkgCrd.CreatePackageInstall()
		if err != nil {
			_ = plController.SendErrorMessage(constants.ERROR_PACKAGE_INSTALL, err.Error())
			return nil, err
		}
		return pipelineRun, err
	case "package-uninstall":
		pipelineRun, err := tknPkgCrd.CreatePackageUninstall()
		if err != nil {
			_ = plController.SendErrorMessage(constants.ERROR_PACKAGE_UNINSTALL, err.Error())
			return nil, err
		}
		return pipelineRun, err
	case "package-update":
		pipelineRun, err := tknPkgCrd.CreatePackageUpdate()
		if err != nil {
			_ = plController.SendErrorMessage(constants.ERROR_PACKAGE_UPDATE, err.Error())
			return nil, err
		}
		return pipelineRun, err
	default:
		return nil, errors.New("invalid cluster operation type")
	}
}
