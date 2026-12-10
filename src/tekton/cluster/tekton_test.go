package cluster_test

import (
	. "github.com/onsi/ginkgo"
	. "github.com/onsi/gomega"
	tektonFake "github.com/tektoncd/pipeline/pkg/client/clientset/versioned/fake"
	"k8s.io/client-go/kubernetes/fake"

	store "github.com/berrybytes/01cloud-store/fake"
	smodel "github.com/berrybytes/01cloud-store/model"
	"github.com/berrybytes/01cloud-tekton-provision/model"
	"github.com/berrybytes/01cloud-tekton-provision/src/tekton/cluster"
)

var tknCrd = cluster.TektonCrd{
	Pipeline: model.Pipeline{
		ClientSet:    fake.NewSimpleClientset(),
		TektonClient: tektonFake.NewSimpleClientset().TektonV1(),
		StoreClient:  store.NewFakeStore(),
		Input: &smodel.CreateClusterRequest{
			ID:              12,
			Name:            "test",
			Namespace:       "testNamespace",
			BucketAccessKey: "bucket-access-key",
			BucketSecretKey: "bucket-secret-key",
			UserAccessKey:   "user-access-key",
			UserSecretKey:   "user-secret-key",
			Region:          "us-east1",
			Type:            "cluster-plan",
		},
	},
}

var _ = Describe("Tekton", func() {
	Context("Valid cluster Plan", func() {
		It("should create plan", func() {
			tknCrd.TaskPath = "../../../data.sample/task-cluster-plan.yaml"
			tknCrd.PipelinePath = "../../../data.sample/pipeline-cluster-plan.yaml"
			tknCrd.PipelineRunPath = "../../../data.sample/pipeline-run-cluster-plan.yaml"
			tknCrd.Input.Type = "cluster-plan"
			tknCrd.ServiceAccountPath = "../../../data.sample/google-service-account.json"
			_, err := tknCrd.CreateClusterPlan()
			Expect(err).NotTo(HaveOccurred())
		})
	})
	Context("Valid cluster Apply", func() {
		It("should create apply", func() {
			tknCrd.TaskPath = "../../../data.sample/task-cluster-apply.yaml"
			tknCrd.PipelinePath = "../../../data.sample/pipeline-cluster-apply.yaml"
			tknCrd.PipelineRunPath = "../../../data.sample/pipeline-run-cluster-apply.yaml"
			tknCrd.Input.Type = "cluster-apply"
			tknCrd.ServiceAccountPath = "../../../data.sample/google-service-account.json"
			_, err := tknCrd.CreateClusterApply()
			Expect(err).NotTo(HaveOccurred())
		})
	})
	Context("Valid cluster Destroy", func() {
		It("should destroy cluster", func() {
			tknCrd.TaskPath = "../../../data.sample/task-cluster-destroy.yaml"
			tknCrd.PipelinePath = "../../../data.sample/pipeline-cluster-destroy.yaml"
			tknCrd.PipelineRunPath = "../../../data.sample/pipeline-run-cluster-destroy.yaml"
			tknCrd.Input.Type = "cluster-destroy"
			tknCrd.ServiceAccountPath = "../../../data.sample/google-service-account.json"
			_, err := tknCrd.CreateClusterDestroy()
			Expect(err).NotTo(HaveOccurred())
		})
	})
})
