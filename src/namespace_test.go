package connection_handler_test

import (
	"context"

	smodel "github.com/berrybytes/01cloud-store/model"
	"github.com/berrybytes/01cloud-tekton-provision/model"
	connection_handler "github.com/berrybytes/01cloud-tekton-provision/src"

	. "github.com/onsi/ginkgo"

	store "github.com/berrybytes/01cloud-store/fake"
	. "github.com/onsi/gomega"
	tektonFake "github.com/tektoncd/pipeline/pkg/client/clientset/versioned/fake"
	"k8s.io/client-go/kubernetes/fake"
)

var plController = connection_handler.PipelineController{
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

var _ = Describe("Namespace", func() {
	ctx := context.Background()
	Context("valid namespace", func() {
		It("shouldn't created namespace", func() {
			err := plController.CreateNamespace(ctx, "testNamespace")
			Expect(err).To(HaveOccurred())
		})

	})
	Context("valid namespace", func() {
		It("should created namespace", func() {
			err := plController.CreateNamespace(ctx, "")
			Expect(err).NotTo(HaveOccurred())
		})
	})

	Context("valid namespace", func() {
		It("should delete namespace", func() {
			err := plController.DeleteNamespace(ctx, "")
			Expect(err).NotTo(HaveOccurred())
		})
	})
	Context("Invalid namespace", func() {
		It("should delete namespace", func() {
			err := plController.DeleteNamespace(ctx, "testNamespace")
			Expect(err).NotTo(HaveOccurred())
		})
	})

})
