package connection_handler

import (
	"fmt"
	"os"

	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"
)

// InitCluster initializes the cluster with config file and
// returns the config and clientset and error
func (wfController *PipelineController) InitCluster() (*rest.Config, *kubernetes.Clientset, error) {
	path := wfController.Pipeline.Input.ConfigPath
	if path != "" {
		if _, err := os.Stat(path); err != nil {
			return nil, nil, fmt.Errorf("cluster config not exits. %s", path)
		}
	}
	config, err := clientcmd.BuildConfigFromFlags("", path)
	if err != nil {
		return nil, nil, err
	}
	client, err := kubernetes.NewForConfig(config)
	return config, client, err
}
