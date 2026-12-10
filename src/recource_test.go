package connection_handler_test

import (
	"context"

	. "github.com/onsi/ginkgo"
	. "github.com/onsi/gomega"
)

var _ = Describe("Recource", func() {
	ctx := context.Background()
	Context("Create Recource", func() {
		It("should created recource", func() {
			err := plController.CreateResource(ctx)
			Expect(err).NotTo(HaveOccurred())
		})

	})
	Context("Create Recource", func() {
		It("should delete recource", func() {
			err := plController.DeleteResource(ctx)
			Expect(err).NotTo(HaveOccurred())
		})

	})
})
