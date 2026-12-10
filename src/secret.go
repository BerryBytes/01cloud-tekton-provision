package connection_handler

import (
	"context"
	"fmt"
	"os"

	"github.com/sirupsen/logrus"
	apiv1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// CreateSecret creates the secret file in the namespace which has name same as namespace
// which is git credential and image repository credentials
//
// It return error if any error occurred else null
func (wfController *PipelineController) CreateSecret(ctx context.Context) error {
	secretData := make(map[string]string)
	secretData["accessKey"] = wfController.Pipeline.Input.BucketAccessKey
	secretData["secretKey"] = wfController.Pipeline.Input.BucketSecretKey
	secretData["AWS_ACCESS_KEY_ID"] = wfController.Pipeline.Input.UserAccessKey
	secretData["AWS_SECRET_ACCESS_KEY"] = wfController.Pipeline.Input.UserSecretKey
	secretData["AWS_DEFAULT_REGION"] = wfController.Pipeline.Input.Region
	namespace := wfController.Pipeline.Input.Namespace
	_, err := wfController.Pipeline.ClientSet.CoreV1().Secrets(namespace).Get(ctx, namespace, metav1.GetOptions{})
	if err != nil {
		nsSpec := &apiv1.Secret{
			ObjectMeta: metav1.ObjectMeta{Namespace: namespace, Name: namespace},
			Type:       "Opaque",
			StringData: secretData,
		}
		_, err := wfController.Pipeline.ClientSet.CoreV1().Secrets(namespace).Create(ctx, nsSpec, metav1.CreateOptions{})
		if err != nil {
			return err
		}
	}
	return nil
}

func (wfController *PipelineController) CreateGcrSecret(ctx context.Context) error {
	secretData := make(map[string][]byte)
	secretData[".dockerconfigjson"] = []byte(os.Getenv("GCR_SECRET"))
	namespace := wfController.Pipeline.Input.Namespace
	_, err := wfController.Pipeline.ClientSet.CoreV1().Secrets(namespace).Get(ctx, namespace, metav1.GetOptions{})
	if err != nil {
		nsSpec := &apiv1.Secret{
			ObjectMeta: metav1.ObjectMeta{Namespace: namespace, Name: "gcrSecret"},
			Type:       "kubernetes.io/dockerconfigjson",
			Data:       secretData,
		}
		_, err := wfController.Pipeline.ClientSet.CoreV1().Secrets(namespace).Create(ctx, nsSpec, metav1.CreateOptions{})
		if err != nil {
			return err
		}
	}
	return nil
}

// DeleteSecret deletes the secret of the namespace.
// It searches for the secret file which has name of namespace and delete it.
func (wfController *PipelineController) DeleteSecret(ctx context.Context) error {
	namespace := wfController.Pipeline.Input.Namespace
	_, err := wfController.Pipeline.ClientSet.CoreV1().Secrets(namespace).Get(ctx, namespace, metav1.GetOptions{})
	if err == nil {
		err := wfController.Pipeline.ClientSet.CoreV1().Secrets(namespace).Delete(ctx, namespace, metav1.DeleteOptions{})
		if err != nil {
			logrus.Errorf("unable to Delete Secret%v", err)
			return err
		}
	}
	err = wfController.Pipeline.ClientSet.CoreV1().Secrets(namespace).Delete(ctx, "gcrSecret", metav1.DeleteOptions{})
	if err != nil {
		logrus.Errorf("unable to Delete Secret%v", err)
		return err
	}
	return nil
}

func (plController *PipelineController) CreateGcsSecret(ctx context.Context) error {
	namespace := plController.Input.Namespace
	gcrBytes, err := os.ReadFile(plController.ServiceAccountPath)
	if err != nil {
		logrus.Error("error occur on read file :: ", err)
		return err
	}
	secret := &apiv1.Secret{
		TypeMeta: metav1.TypeMeta{
			APIVersion: "v1",
			Kind:       "Secret",
		},
		ObjectMeta: metav1.ObjectMeta{
			Name:      plController.Input.Namespace,
			Namespace: plController.Input.Namespace,
		},
		Data: map[string][]byte{
			"service_account.json": gcrBytes,
		},
		Type: "kubernetes.io/opaque",
	}
	_, err = plController.ClientSet.CoreV1().Secrets(namespace).Get(ctx, namespace, metav1.GetOptions{})
	if err == nil {
		_ = plController.ClientSet.CoreV1().Secrets(namespace).Delete(ctx, namespace, metav1.DeleteOptions{})
	}
	_, err = plController.ClientSet.CoreV1().Secrets(namespace).Create(ctx, secret, metav1.CreateOptions{})
	if err != nil {
		return err
	}
	fmt.Println("secret created :: ", secret)
	return nil
}
