package connection_handler_test

import (
	. "github.com/onsi/ginkgo"
	. "github.com/onsi/gomega"
)

var _ = Describe("Pipeline", func() {
	Context("cluster plan", func() {
		It("plan cluster", func() {
			plController.TaskPath = "../data.sample/task-cluster-plan.yaml"
			plController.PipelinePath = "../data.sample/pipeline-cluster-plan.yaml"
			plController.PipelineRunPath = "../data.sample/pipeline-run-cluster-plan.yaml"
			plController.Input.Type = "cluster-plan"
			plController.ServiceAccountPath = "../data.sample/google-service-account.json"
			_, err := plController.CreateClusterPipeline()
			Expect(err).NotTo(HaveOccurred())
		})

	})
})
