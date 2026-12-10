package cluster

import (
	"encoding/base64"
	"fmt"
	"os"
	"strconv"

	"github.com/sirupsen/logrus"
	v1 "github.com/tektoncd/pipeline/pkg/apis/pipeline/v1"
)

func (plController *TektonCrd) initClusterPipeline(pl *v1.Pipeline) (*v1.Pipeline, error) {
	// pl.Name = plController.Input.Namespace
	params, err := plController.GetClusterPipelineTaskParam()
	if err != nil {
		logrus.Info("error occur on get pipeline task.", err)
		return nil, err
	}
	for i := range pl.Spec.Tasks {
		pl.Spec.Tasks[i].Params = *params
	}
	return pl, nil
}

func (plController *TektonCrd) GetClusterPipelineTaskParam() (*[]v1.Param, error) {
	crdBytes, err := os.ReadFile(plController.ServiceAccountPath)
	if err != nil {
		logrus.Error("error occur on read file :: ", err)
		return nil, err
	}
	return &[]v1.Param{
			{
				Name:  "region",
				Value: *v1.NewStructuredValues(plController.Input.Region),
			},
			{
				Name:  "accessKey",
				Value: *v1.NewStructuredValues(plController.Input.UserAccessKey),
			},
			{
				Name:  "secretKey",
				Value: *v1.NewStructuredValues(plController.Input.UserSecretKey),
			},
			{
				Name:  "bucket",
				Value: *v1.NewStructuredValues(plController.Input.BucketName),
			},
			{
				Name:  "object",
				Value: *v1.NewStructuredValues(plController.Input.BucketPath),
			},
			{
				Name:  "service-account",
				Value: *v1.NewStructuredValues(string(crdBytes)),
			},
		},
		nil
}

func (plController *TektonCrd) initVClusterPipeline(pl *v1.Pipeline) (*v1.Pipeline, error) {
	params, err := plController.GetVClusterPipelineTaskParam()
	if err != nil {
		logrus.Info("error occur on get pipeline task.", err)
		return nil, err
	}
	for i := range pl.Spec.Tasks {
		pl.Spec.Tasks[i].Params = *params
	}
	return pl, nil
}

func (plController *TektonCrd) GetVClusterPipelineTaskParam() (*[]v1.Param, error) {
	vClusterScriptPath := os.Getenv("VCLUSTER_SCRIPT_FILE_PATH")
	if vClusterScriptPath == "" {
		vClusterScriptPath = "./data.sample/vcluster/vcluster.sh"
	}
	zeroneAPIURL := os.Getenv("ZERONE_API_URL")
	if zeroneAPIURL == "" {
		zeroneAPIURL = "https://api.test.01cloud.dev"
	}
	clusterID, err := strconv.ParseUint(plController.Input.UserAccessKey, 10, 64)
	if err != nil {
		return nil, err
	}
	zeroneUpdateEndpont := fmt.Sprintf("%s/cluster/%d", zeroneAPIURL, clusterID)
	vClusterAPIURL := os.Getenv("VCLUSTER_API_URL")
	if vClusterAPIURL == "" {
		vClusterAPIURL = "https://zerone-4409-9534.01cloud.com/v1"
	}
	vClusterScript, err := os.ReadFile(vClusterScriptPath)
	if err != nil {
		logrus.Error("error occur on read file :: ", err)
		return nil, err
	}
	return &[]v1.Param{
			{
				Name:  "name",
				Value: *v1.NewStructuredValues(plController.Input.Name),
			},
			{
				Name:  "region",
				Value: *v1.NewStructuredValues(plController.Input.Region),
			},
			{
				Name:  "subscription_id",
				Value: *v1.NewStructuredValues(plController.Input.SubscriptonID),
			},
			{
				Name:  "zerone_token",
				Value: *v1.NewStructuredValues(plController.Input.ZeroneAPIKEY),
			},
			{
				Name:  "vcluster_token",
				Value: *v1.NewStructuredValues(plController.Input.VClusterAPIKEY),
			},
			{
				Name:  "update_config_url",
				Value: *v1.NewStructuredValues(zeroneUpdateEndpont),
			},
			{
				Name:  "vcluster_api_url",
				Value: *v1.NewStructuredValues(vClusterAPIURL),
			},
			{
				Name:  "script",
				Value: *v1.NewStructuredValues(base64.StdEncoding.EncodeToString(vClusterScript)),
			},
		},
		nil
}
