/*
Copyright 2025 Open Cluster Management.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package controller

import (
	"context"
	"errors"
	"testing"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	kubefake "k8s.io/client-go/kubernetes/fake"
	clienttesting "k8s.io/client-go/testing"
)

func resourceProxySecret(namespace, cert string) *corev1.Secret {
	return &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{Name: ArgoCDAgentResourceProxyTLSSecretName, Namespace: namespace},
		Type:       corev1.SecretTypeTLS,
		Data:       map[string][]byte{corev1.TLSCertKey: []byte(cert)},
	}
}

func restartStamp(t *testing.T, kube *kubefake.Clientset, namespace string) string {
	t.Helper()
	dep, err := kube.AppsV1().Deployments(namespace).Get(context.Background(), "argocd-agent-principal", metav1.GetOptions{})
	if err != nil {
		t.Fatalf("get principal deployment: %v", err)
	}
	return dep.Spec.Template.ObjectMeta.Annotations[restartAnnotationKey]
}

// The principal loads the resource proxy keypair once at startup, so a rotation of that
// secret must restart it, even when the principal was just restarted for its own cert.
func TestRestartPrincipalIfResourceProxyCertChanged(t *testing.T) {
	const namespace = "argocd"
	r := &GitOpsClusterReconciler{}
	ctx := context.Background()

	tests := []struct {
		name        string
		before      []byte
		errBefore   error
		current     string // "" means the secret does not exist
		getErr      bool
		noDeploy    bool
		wantRestart bool
	}{
		{name: "rotated certificate restarts the principal", before: []byte("old"), current: "new", wantRestart: true},
		{name: "unchanged certificate does not restart", before: []byte("same"), current: "same"},
		{name: "first issuance restarts the principal", before: nil, current: "new", wantRestart: true},
		{name: "read error before rotation skips the decision", before: []byte("old"), errBefore: errors.New("timeout"), current: "new"},
		{name: "read error after rotation skips the decision", before: []byte("old"), current: "new", getErr: true},
		{name: "missing principal deployment is non-fatal", before: []byte("old"), current: "new", noDeploy: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var objects []runtime.Object
			if !tt.noDeploy {
				objects = append(objects, principalDeployment("argocd-agent-principal", namespace))
			}
			if tt.current != "" {
				objects = append(objects, resourceProxySecret(namespace, tt.current))
			}
			kube := kubefake.NewSimpleClientset(objects...)
			if tt.getErr {
				kube.PrependReactor("get", "secrets", func(clienttesting.Action) (bool, runtime.Object, error) {
					return true, nil, errors.New("throttled")
				})
			}
			got := r.restartPrincipalIfCertChanged(ctx, kube, namespace, ArgoCDAgentResourceProxyTLSSecretName, tt.before, tt.errBefore)
			if got != tt.wantRestart {
				t.Fatalf("restarted = %v, want %v", got, tt.wantRestart)
			}
			if !tt.noDeploy {
				stamped := restartStamp(t, kube, namespace) != ""
				if stamped != tt.wantRestart {
					t.Fatalf("restart annotation present = %v, want %v", stamped, tt.wantRestart)
				}
			}
		})
	}
}

// Both certificates rotate in one reconcile, seconds or less apart. Each change must roll the
// Deployment, so consecutive restarts must produce different pod-template annotations.
func TestConsecutivePrincipalRestartsBothRoll(t *testing.T) {
	const namespace = "argocd"
	r := &GitOpsClusterReconciler{}
	kube := kubefake.NewSimpleClientset(principalDeployment("argocd-agent-principal", namespace))
	if err := r.restartPrincipalDeployment(context.Background(), kube, namespace); err != nil {
		t.Fatalf("first restart: %v", err)
	}
	first := restartStamp(t, kube, namespace)
	if err := r.restartPrincipalDeployment(context.Background(), kube, namespace); err != nil {
		t.Fatalf("second restart: %v", err)
	}
	if second := restartStamp(t, kube, namespace); second == first {
		t.Fatalf("second restart reused annotation %q; the Deployment would not roll again", first)
	}
}
