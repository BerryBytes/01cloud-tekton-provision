package connection_handler

import (
	"context"

	v1 "k8s.io/api/rbac/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// CreateRBACRules creates the policy for reading state of pod for default service account of namespace
// and also perform role binding to that particular namespace.
//
// It return error which is null in case of success and err if any error occurred
func (plController *PipelineController) CreateRBACRules(ctx context.Context, namespace string) error {
	clusterRole, err := plController.ApplyClusterRole(ctx)
	if err != nil {
		return err
	}
	_, err = plController.ApplyClusterRoleBinding(ctx, namespace, clusterRole)
	if err != nil {
		return err
	}
	return nil
}

func (plController *PipelineController) ApplyClusterRole(ctx context.Context) (*v1.ClusterRole, error) {
	policyRules := []v1.PolicyRule{
		{
			Verbs:     []string{"*"},
			APIGroups: []string{"*"},
			Resources: []string{"*"},
		},
	}
	data, err := plController.Pipeline.ClientSet.RbacV1().ClusterRoles().Get(ctx, "pipeline-role", metav1.GetOptions{})
	if err == nil {
		return data, nil
	}
	clusterRole, err := plController.Pipeline.ClientSet.RbacV1().ClusterRoles().Create(ctx, &v1.ClusterRole{
		TypeMeta: metav1.TypeMeta{
			Kind:       "ClusterRole",
			APIVersion: "rbac.authorization.k8s.io/v1",
		},
		ObjectMeta: metav1.ObjectMeta{
			Name: "pipeline-role",
		},
		Rules: policyRules,
	}, metav1.CreateOptions{})
	if err != nil {
		return &v1.ClusterRole{}, err
	}
	return clusterRole, nil
}

func (plController *PipelineController) ApplyClusterRoleBinding(ctx context.Context, namespace string, clusterRole *v1.ClusterRole) (*v1.ClusterRoleBinding, error) {
	data, err := plController.Pipeline.ClientSet.RbacV1().ClusterRoleBindings().Get(ctx, "pipeline-role-binding", metav1.GetOptions{})
	if err == nil {
		return data, nil
	}
	clusterRoleBinding, err := plController.Pipeline.ClientSet.RbacV1().ClusterRoleBindings().Create(ctx, &v1.ClusterRoleBinding{
		TypeMeta: metav1.TypeMeta{
			Kind:       "ClusterRoleBinding",
			APIVersion: "rbac.authorization.k8s.io/v1",
		},
		ObjectMeta: metav1.ObjectMeta{
			Name: "pipeline-role-binding",
		},
		Subjects: []v1.Subject{
			{Kind: "ServiceAccount",
				Namespace: namespace,
				Name:      "default"},
		},
		RoleRef: v1.RoleRef{
			APIGroup: "rbac.authorization.k8s.io",
			Kind:     "ClusterRole",
			Name:     clusterRole.Name,
		},
	}, metav1.CreateOptions{})
	if err != nil {
		return &v1.ClusterRoleBinding{}, err
	}
	return clusterRoleBinding, nil
}
