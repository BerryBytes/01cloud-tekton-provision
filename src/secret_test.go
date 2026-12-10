package connection_handler_test

import (
	"context"

	. "github.com/onsi/ginkgo"
	. "github.com/onsi/gomega"
)

var _ = Describe("Secret", func() {
	ctx := context.Background()
	Context("Create secret", func() {
		It("should created secret", func() {
			err := plController.CreateGcrSecret(ctx)
			Expect(err).NotTo(HaveOccurred())
		})

	})
	Context("Create secret", func() {
		It("should created secret", func() {
			err := plController.CreateSecret(ctx)
			Expect(err).NotTo(HaveOccurred())
		})

	})

	Context("Delete secret", func() {
		It("should delete secret", func() {
			err := plController.DeleteSecret(ctx)
			Expect(err).NotTo(HaveOccurred())
		})

	})

	// Context("Create secret", func() {
	// 	It("should created secret", func() {
	// 		err := plController.CreateGcsSecret(ctx)
	// 		plController.ServiceAccountPath = "../data.sample/google-service-account.json"
	// 		Expect(err).NotTo(HaveOccurred())
	// 	})
	// })

	// Context("Create secret", func() {
	// 	It("shouldn't created secret", func() {
	// 		err := plController.CreateGcsSecret(ctx)
	// 		plController.ServiceAccountPath = ""
	// 		Expect(err).To(HaveOccurred())
	// 	})

	// })
})
