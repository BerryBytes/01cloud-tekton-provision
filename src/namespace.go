package connection_handler

import (
	"context"

	"github.com/sirupsen/logrus"
	apiv1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// CreateNamespace creates the namespace for running the create cluster, each user create and destroy cluster under their own namespace
func (wfController *PipelineController) CreateNamespace(ctx context.Context, namespace string) error {
	_, err := wfController.Pipeline.ClientSet.CoreV1().Namespaces().Get(ctx, namespace, metav1.GetOptions{})
	if err != nil {
		nsSpec := &apiv1.Namespace{ObjectMeta: metav1.ObjectMeta{Namespace: namespace, Name: namespace}}
		_, err := wfController.Pipeline.ClientSet.CoreV1().Namespaces().Create(ctx, nsSpec, metav1.CreateOptions{})
		if err != nil {
			return err
		}
		err = wfController.CreateRBACRules(ctx, namespace)
		if err != nil {
			return err
		}
	}
	return nil
}

func (wfController *PipelineController) DeleteNamespace(ctx context.Context, namespace string) error {
	_, err := wfController.Pipeline.ClientSet.CoreV1().Namespaces().Get(ctx, namespace, metav1.GetOptions{})
	if err == nil {
		//nsSpec := &apiv1.Namespace{ObjectMeta: metav1.ObjectMeta{Namespace: namespace, Name: namespace}}
		err := wfController.Pipeline.ClientSet.CoreV1().Namespaces().Delete(ctx, namespace, metav1.DeleteOptions{})
		if err != nil {
			logrus.Errorf("unable to delete namespace%v", err)
			return err
		}
	}
	return nil
}
