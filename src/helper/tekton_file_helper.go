package helper

import "os"

var files = map[string]interface{}{
	"cluster-plan":       []string{"/task-cluster-plan.yaml", "/pipeline-cluster-plan.yaml", "/pipeline-run-cluster-plan.yaml"},
	"cluster-apply":      []string{"/task-cluster-apply.yaml", "/pipeline-cluster-apply.yaml", "/pipeline-run-cluster-apply.yaml"},
	"cluster-destroy":    []string{"/task-cluster-destroy.yaml", "/pipeline-cluster-destroy.yaml", "/pipeline-run-cluster-destroy.yaml"},
	"vcluster-provision": []string{"/vcluster/task-provision.yaml", "/vcluster/pipeline-provision.yaml", "/vcluster/pipeline-run-provision.yaml"},
}

func TektonFileHelper(taskType string) (taskBytes, pipelineBytes, pipelineRunBytes string) {
	if v, ok := files[taskType]; ok {
		w, _ := v.([]string)
		home := os.Getenv("TEKTON_FILE_PATH")
		return home + w[0], home + w[1], home + w[2]
	}
	return "", "", ""
}
