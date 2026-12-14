//go:build e2e
// +build e2e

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

package e2e

import (
	"fmt"
	"os/exec"
	"strings"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"open-cluster-management.io/argocd-pull-integration/test/utils"
)

var _ = Describe("Argo CD Agent Pull Model E2E", Label("advanced-pull"), Ordered, func() {
	SetDefaultEventuallyTimeout(5 * time.Minute)
	SetDefaultEventuallyPollingInterval(5 * time.Second)

	const (
		appSetName      = "test-appset"
		targetNamespace = "guestbook"
	)

	BeforeAll(func() {
		By("Verifying test environment is ready")
		cmd := exec.Command("kubectl", "config", "get-contexts", hubContext)
		_, err := utils.Run(cmd)
		Expect(err).NotTo(HaveOccurred(), "Hub context should exist - run 'make test-e2e-full' to set up")

		cmd = exec.Command("kubectl", "config", "get-contexts", cluster1Context)
		_, err = utils.Run(cmd)
		Expect(err).NotTo(HaveOccurred(), "Spoke context should exist - run 'make test-e2e-full' to set up")
	})

	AfterAll(func() {
		By("Test complete - clusters preserved for inspection")
		fmt.Fprintf(GinkgoWriter, "\n")
		fmt.Fprintf(GinkgoWriter, "Clusters have been preserved for inspection:\n")
		fmt.Fprintf(GinkgoWriter, "  Hub: kubectl config use-context kind-hub\n")
		fmt.Fprintf(GinkgoWriter, "  Spoke: kubectl config use-context kind-cluster1\n")
		fmt.Fprintf(GinkgoWriter, "\n")
	})

	Context("Addon Deployment", func() {
		It("should deploy the GitOpsCluster controller on hub", func() {
			By("verifying controller deployment exists on hub")
			Eventually(func(g Gomega) {
				cmd := exec.Command("kubectl", "--context", hubContext,
					"get", "deployment", "argocd-pull-integration-controller",
					"-n", argoCDNamespace,
					"-o", "jsonpath={.status.availableReplicas}")
				output, err := utils.Run(cmd)
				g.Expect(err).NotTo(HaveOccurred())
				g.Expect(output).To(Equal("1"))
			}).Should(Succeed())

			By("verifying controller pod is running on hub")
			Eventually(func(g Gomega) {
				cmd := exec.Command("kubectl", "--context", hubContext,
					"get", "pods",
					"-l", "app.kubernetes.io/name=argocd-pull-integration-controller",
					"-n", argoCDNamespace,
					"-o", "jsonpath={.items[0].status.phase}")
				output, err := utils.Run(cmd)
				g.Expect(err).NotTo(HaveOccurred())
				g.Expect(output).To(Equal("Running"))
			}).Should(Succeed())
		})

		It("should verify GitOpsCluster status conditions on hub", func() {
			By("verifying GitOpsCluster exists")
			Eventually(func(g Gomega) {
				cmd := exec.Command("kubectl", "--context", hubContext,
					"get", "gitopscluster", "gitops-cluster",
					"-n", argoCDNamespace)
				_, err := utils.Run(cmd)
				g.Expect(err).NotTo(HaveOccurred())
			}).Should(Succeed())

			By("verifying GitOpsCluster RBACReady condition")
			Eventually(func(g Gomega) {
				cmd := exec.Command("kubectl", "--context", hubContext,
					"get", "gitopscluster", "gitops-cluster",
					"-n", argoCDNamespace,
					"-o", "jsonpath={.status.conditions[?(@.type=='RBACReady')].status}")
				output, err := utils.Run(cmd)
				g.Expect(err).NotTo(HaveOccurred())
				g.Expect(output).To(Equal("True"))
			}).Should(Succeed())

			By("verifying GitOpsCluster ServerDiscovered condition")
			Eventually(func(g Gomega) {
				cmd := exec.Command("kubectl", "--context", hubContext,
					"get", "gitopscluster", "gitops-cluster",
					"-n", argoCDNamespace,
					"-o", "jsonpath={.status.conditions[?(@.type=='ServerDiscovered')].status}")
				output, err := utils.Run(cmd)
				g.Expect(err).NotTo(HaveOccurred())
				g.Expect(output).To(Equal("True"))
			}).Should(Succeed())

			By("verifying GitOpsCluster JWTSecretReady condition")
			Eventually(func(g Gomega) {
				cmd := exec.Command("kubectl", "--context", hubContext,
					"get", "gitopscluster", "gitops-cluster",
					"-n", argoCDNamespace,
					"-o", "jsonpath={.status.conditions[?(@.type=='JWTSecretReady')].status}")
				output, err := utils.Run(cmd)
				g.Expect(err).NotTo(HaveOccurred())
				g.Expect(output).To(Equal("True"))
			}).Should(Succeed())

			By("verifying GitOpsCluster CACertificateReady condition")
			Eventually(func(g Gomega) {
				cmd := exec.Command("kubectl", "--context", hubContext,
					"get", "gitopscluster", "gitops-cluster",
					"-n", argoCDNamespace,
					"-o", "jsonpath={.status.conditions[?(@.type=='CACertificateReady')].status}")
				output, err := utils.Run(cmd)
				g.Expect(err).NotTo(HaveOccurred())
				g.Expect(output).To(Equal("True"))
			}).Should(Succeed())

			By("verifying GitOpsCluster PrincipalCertificateReady condition")
			Eventually(func(g Gomega) {
				cmd := exec.Command("kubectl", "--context", hubContext,
					"get", "gitopscluster", "gitops-cluster",
					"-n", argoCDNamespace,
					"-o", "jsonpath={.status.conditions[?(@.type=='PrincipalCertificateReady')].status}")
				output, err := utils.Run(cmd)
				g.Expect(err).NotTo(HaveOccurred())
				g.Expect(output).To(Equal("True"))
			}).Should(Succeed())

			By("verifying GitOpsCluster ResourceProxyCertificateReady condition")
			Eventually(func(g Gomega) {
				cmd := exec.Command("kubectl", "--context", hubContext,
					"get", "gitopscluster", "gitops-cluster",
					"-n", argoCDNamespace,
					"-o", "jsonpath={.status.conditions[?(@.type=='ResourceProxyCertificateReady')].status}")
				output, err := utils.Run(cmd)
				g.Expect(err).NotTo(HaveOccurred())
				g.Expect(output).To(Equal("True"))
			}).Should(Succeed())

			By("verifying GitOpsCluster PlacementEvaluated condition")
			Eventually(func(g Gomega) {
				cmd := exec.Command("kubectl", "--context", hubContext,
					"get", "gitopscluster", "gitops-cluster",
					"-n", argoCDNamespace,
					"-o", "jsonpath={.status.conditions[?(@.type=='PlacementEvaluated')].status}")
				output, err := utils.Run(cmd)
				g.Expect(err).NotTo(HaveOccurred())
				g.Expect(output).To(Equal("True"))
			}).Should(Succeed())

			By("verifying GitOpsCluster ClustersImported condition")
			Eventually(func(g Gomega) {
				cmd := exec.Command("kubectl", "--context", hubContext,
					"get", "gitopscluster", "gitops-cluster",
					"-n", argoCDNamespace,
					"-o", "jsonpath={.status.conditions[?(@.type=='ClustersImported')].status}")
				output, err := utils.Run(cmd)
				g.Expect(err).NotTo(HaveOccurred())
				g.Expect(output).To(Equal("True"))
			}).Should(Succeed())

			By("verifying GitOpsCluster ManifestWorkCreated condition")
			Eventually(func(g Gomega) {
				cmd := exec.Command("kubectl", "--context", hubContext,
					"get", "gitopscluster", "gitops-cluster",
					"-n", argoCDNamespace,
					"-o", "jsonpath={.status.conditions[?(@.type=='ManifestWorkCreated')].status}")
				output, err := utils.Run(cmd)
				g.Expect(err).NotTo(HaveOccurred())
				g.Expect(output).To(Equal("True"))
			}).Should(Succeed())

		By("verifying GitOpsCluster ArgoCDCRDelivered condition (auto-generated CR)")
		Eventually(func(g Gomega) {
			cmd := exec.Command("kubectl", "--context", hubContext,
				"get", "gitopscluster", "gitops-cluster",
				"-n", argoCDNamespace,
				"-o", "jsonpath={.status.conditions[?(@.type=='ArgoCDCRDelivered')].status}")
			output, err := utils.Run(cmd)
			g.Expect(err).NotTo(HaveOccurred())
			g.Expect(output).To(Equal("True"))
		}).Should(Succeed())

		By("verifying GitOpsCluster AddonConfigured condition")
		Eventually(func(g Gomega) {
			cmd := exec.Command("kubectl", "--context", hubContext,
				"get", "gitopscluster", "gitops-cluster",
				"-n", argoCDNamespace,
				"-o", "jsonpath={.status.conditions[?(@.type=='AddonConfigured')].status}")
			output, err := utils.Run(cmd)
			g.Expect(err).NotTo(HaveOccurred())
			g.Expect(output).To(Equal("True"))
		}).Should(Succeed())
	})

		It("should create ClusterManagementAddOn on hub", func() {
			By("verifying ClusterManagementAddOn exists")
			Eventually(func(g Gomega) {
				cmd := exec.Command("kubectl", "--context", hubContext,
					"get", "clustermanagementaddon", "argocd-agent-addon")
				_, err := utils.Run(cmd)
				g.Expect(err).NotTo(HaveOccurred())
			}).Should(Succeed())
		})

		It("should verify all ArgoCD pods running on hub", func() {
			By("verifying ArgoCD principal pod is running")
			Eventually(func(g Gomega) {
				cmd := exec.Command("kubectl", "--context", hubContext,
					"get", "pods",
					"-n", argoCDNamespace,
					"-l", "app.kubernetes.io/name=argocd-agent-principal",
					"-o", "jsonpath={.items[0].status.phase}")
				output, err := utils.Run(cmd)
				g.Expect(err).NotTo(HaveOccurred())
				g.Expect(output).To(Equal("Running"))
			}).Should(Succeed(), podsAndEvents(hubContext, argoCDNamespace))

			By("verifying ArgoCD redis pod is running on hub")
			Eventually(func(g Gomega) {
				cmd := exec.Command("kubectl", "--context", hubContext,
					"get", "pods",
					"-n", argoCDNamespace,
					"-l", "app.kubernetes.io/name=argocd-redis",
					"-o", "jsonpath={.items[0].status.phase}")
				output, err := utils.Run(cmd)
				g.Expect(err).NotTo(HaveOccurred())
				g.Expect(output).To(Equal("Running"))
			}).Should(Succeed(), podsAndEvents(hubContext, argoCDNamespace))

			By("verifying ArgoCD repo-server pod is running on hub")
			Eventually(func(g Gomega) {
				cmd := exec.Command("kubectl", "--context", hubContext,
					"get", "pods",
					"-n", argoCDNamespace,
					"-l", "app.kubernetes.io/name=argocd-repo-server",
					"-o", "jsonpath={.items[0].status.phase}")
				output, err := utils.Run(cmd)
				g.Expect(err).NotTo(HaveOccurred())
				g.Expect(output).To(Equal("Running"))
			}).Should(Succeed(), podsAndEvents(hubContext, argoCDNamespace))

			By("verifying ArgoCD server pod is running on hub")
			Eventually(func(g Gomega) {
				cmd := exec.Command("kubectl", "--context", hubContext,
					"get", "pods",
					"-n", argoCDNamespace,
					"-l", "app.kubernetes.io/name=argocd-server",
					"-o", "jsonpath={.items[0].status.phase}")
				output, err := utils.Run(cmd)
				g.Expect(err).NotTo(HaveOccurred())
				g.Expect(output).To(Equal("Running"))
			}).Should(Succeed(), podsAndEvents(hubContext, argoCDNamespace))
		})

		It("should reconcile GitOpsCluster and create ManagedClusterAddOn", func() {
			By("verifying GitOpsCluster is created")
			Eventually(func(g Gomega) {
				cmd := exec.Command("kubectl", "--context", hubContext,
					"get", "gitopscluster", "gitops-cluster",
					"-n", argoCDNamespace)
				_, err := utils.Run(cmd)
				g.Expect(err).NotTo(HaveOccurred())
			}).Should(Succeed())

			By("verifying ManagedClusterAddOn is created for cluster1")
			Eventually(func(g Gomega) {
				cmd := exec.Command("kubectl", "--context", hubContext,
					"get", "managedclusteraddon", "argocd-agent-addon",
					"-n", "cluster1")
				_, err := utils.Run(cmd)
				g.Expect(err).NotTo(HaveOccurred())
			}).Should(Succeed())
		})

		It("should deploy addon agent on spoke cluster", func() {
			By("verifying addon deployment exists on cluster1")
			Eventually(func(g Gomega) {
				cmd := exec.Command("kubectl", "--context", cluster1Context,
					"get", "deployment", "argocd-agent-addon",
					"-n", addonNamespace,
					"-o", "jsonpath={.status.availableReplicas}")
				output, err := utils.Run(cmd)
				g.Expect(err).NotTo(HaveOccurred())
				g.Expect(output).To(Equal("1"))
			}).Should(Succeed())

			By("verifying addon pod is running on cluster1")
			Eventually(func(g Gomega) {
				cmd := exec.Command("kubectl", "--context", cluster1Context,
					"get", "pods",
					"-l", "app=argocd-agent-addon",
					"-n", addonNamespace,
					"-o", "jsonpath={.items[0].status.phase}")
				output, err := utils.Run(cmd)
				g.Expect(err).NotTo(HaveOccurred())
				g.Expect(output).To(Equal("Running"))
			}).Should(Succeed())
		})

		It("should deploy ArgoCD operator on spoke cluster", func() {
			By("verifying operator namespace exists")
			Eventually(func(g Gomega) {
				cmd := exec.Command("kubectl", "--context", cluster1Context,
					"get", "namespace", operatorNamespace)
				_, err := utils.Run(cmd)
				g.Expect(err).NotTo(HaveOccurred())
			}).Should(Succeed())

			By("verifying operator deployment exists")
			Eventually(func(g Gomega) {
				cmd := exec.Command("kubectl", "--context", cluster1Context,
					"get", "deployment",
					"-n", operatorNamespace,
					"-l", "app.kubernetes.io/managed-by=argocd-agent-addon",
					"-o", "jsonpath={.items[0].status.availableReplicas}")
				output, err := utils.Run(cmd)
				g.Expect(err).NotTo(HaveOccurred())
				g.Expect(output).NotTo(BeEmpty())
			}).Should(Succeed())
		})

		It("should deploy ArgoCD agent on spoke cluster", func() {
			By("verifying ArgoCD namespace exists")
			Eventually(func(g Gomega) {
				cmd := exec.Command("kubectl", "--context", cluster1Context,
					"get", "namespace", argoCDNamespace)
				_, err := utils.Run(cmd)
				g.Expect(err).NotTo(HaveOccurred())
			}).Should(Succeed())

			By("verifying ArgoCD CR is created")
			Eventually(func(g Gomega) {
				cmd := exec.Command("kubectl", "--context", cluster1Context,
					"get", "argocd", "argocd",
					"-n", argoCDNamespace)
				_, err := utils.Run(cmd)
				g.Expect(err).NotTo(HaveOccurred())
			}).Should(Succeed())

			By("verifying ArgoCD agent pod is running")
			var agentPodName string
			Eventually(func(g Gomega) {
				cmd := exec.Command("kubectl", "--context", cluster1Context,
					"get", "pods",
					"-n", argoCDNamespace,
					"-l", "app.kubernetes.io/name=argocd-agent-agent",
					"-o", "jsonpath={.items[0].metadata.name}")
				output, err := utils.Run(cmd)
				g.Expect(err).NotTo(HaveOccurred())
				g.Expect(output).NotTo(BeEmpty())
				agentPodName = output
			}).Should(Succeed())

			Eventually(func(g Gomega) {
				cmd := exec.Command("kubectl", "--context", cluster1Context,
					"get", "pod", agentPodName,
					"-n", argoCDNamespace,
					"-o", "jsonpath={.status.phase}")
				output, err := utils.Run(cmd)
				g.Expect(err).NotTo(HaveOccurred())
				g.Expect(output).To(Equal("Running"))
			}).Should(Succeed())

			By("verifying ArgoCD application-controller pod is running")
			Eventually(func(g Gomega) {
				cmd := exec.Command("kubectl", "--context", cluster1Context,
					"get", "pods",
					"-n", argoCDNamespace,
					"-l", "app.kubernetes.io/name=argocd-application-controller",
					"-o", "jsonpath={.items[0].status.phase}")
				output, err := utils.Run(cmd)
				g.Expect(err).NotTo(HaveOccurred())
				g.Expect(output).To(Equal("Running"))
			}).Should(Succeed())

			By("verifying ArgoCD redis pod is running on cluster1")
			Eventually(func(g Gomega) {
				cmd := exec.Command("kubectl", "--context", cluster1Context,
					"get", "pods",
					"-n", argoCDNamespace,
					"-l", "app.kubernetes.io/name=argocd-redis",
					"-o", "jsonpath={.items[0].status.phase}")
				output, err := utils.Run(cmd)
				g.Expect(err).NotTo(HaveOccurred())
				g.Expect(output).To(Equal("Running"))
			}).Should(Succeed())

			By("verifying ArgoCD repo-server pod is running on cluster1")
			Eventually(func(g Gomega) {
				cmd := exec.Command("kubectl", "--context", cluster1Context,
					"get", "pods",
					"-n", argoCDNamespace,
					"-l", "app.kubernetes.io/name=argocd-repo-server",
					"-o", "jsonpath={.items[0].status.phase}")
				output, err := utils.Run(cmd)
				g.Expect(err).NotTo(HaveOccurred())
				g.Expect(output).To(Equal("Running"))
			}).Should(Succeed())
		})
	})

	Context("Application Sync via ApplicationSet and argocd-agent", func() {
		var appName string

		It("should sync AppProject from hub to spoke", func() {
			By("creating AppProject on hub argocd namespace")
			appProjectYAML := `apiVersion: argoproj.io/v1alpha1
kind: AppProject
metadata:
  name: default
  namespace: argocd
  labels:
    e2e-sync-test: "true"
spec:
  clusterResourceWhitelist:
  - group: '*'
    kind: '*'
  destinations:
  - namespace: '*'
    server: '*'
  sourceRepos:
  - '*'
  sourceNamespaces:
  - '*'`
			cmd := exec.Command("kubectl", "--context", hubContext, "apply", "-f", "-")
			cmd.Stdin = strings.NewReader(appProjectYAML)
			_, err := utils.Run(cmd)
			Expect(err).NotTo(HaveOccurred())

			By("verifying AppProject synced to spoke cluster argocd namespace")
			Eventually(func(g Gomega) {
				cmd := exec.Command("kubectl", "--context", cluster1Context,
					"get", "appproject", "default",
					"-n", argoCDNamespace,
					"-o", "jsonpath={.metadata.labels.e2e-sync-test}")
				output, err := utils.Run(cmd)
				g.Expect(err).NotTo(HaveOccurred())
				g.Expect(output).To(Equal("true"))
			}, 30*time.Second).Should(Succeed())

			By("verifying AppProject spec on spoke")
			Eventually(func(g Gomega) {
				cmd := exec.Command("kubectl", "--context", cluster1Context,
					"get", "appproject", "default",
					"-n", argoCDNamespace,
					"-o", "jsonpath={.spec.sourceRepos[0]}")
				output, err := utils.Run(cmd)
				g.Expect(err).NotTo(HaveOccurred())
				g.Expect(output).To(Equal("*"))
			}).Should(Succeed())
		})

		It("should create ApplicationSet on hub", func() {
			By("creating test ApplicationSet on hub using clusterDecisionResource generator")
			appSetYaml := fmt.Sprintf(`
apiVersion: argoproj.io/v1alpha1
kind: ApplicationSet
metadata:
  name: %s
  namespace: %s
spec:
  generators:
  - clusterDecisionResource:
      configMapRef: ocm-placement-generator
      labelSelector:
        matchLabels:
          cluster.open-cluster-management.io/placement: placement
      requeueAfterSeconds: 30
  template:
    metadata:
      name: '{{name}}-app'
    spec:
      destination:
        name: '{{name}}'
        namespace: %s
      project: default
      source:
        path: guestbook
        repoURL: https://github.com/argoproj/argocd-example-apps.git
        targetRevision: HEAD
      syncPolicy:
        automated:
          prune: true
          selfHeal: true
        syncOptions:
        - CreateNamespace=true
`, appSetName, argoCDNamespace, targetNamespace)

			cmd := exec.Command("kubectl", "--context", hubContext, "apply", "-f", "-")
			cmd.Stdin = strings.NewReader(appSetYaml)
			_, err := utils.Run(cmd)
			Expect(err).NotTo(HaveOccurred())

			By("verifying ApplicationSet is created on hub")
			Eventually(func(g Gomega) {
				cmd := exec.Command("kubectl", "--context", hubContext,
					"get", "applicationset", appSetName,
					"-n", argoCDNamespace)
				_, err := utils.Run(cmd)
				g.Expect(err).NotTo(HaveOccurred())
			}).Should(Succeed())

			fmt.Fprintf(GinkgoWriter, "ApplicationSet %s created successfully\n", appSetName)
		})

		It("should create Application from ApplicationSet in argocd namespace", func() {
			By("verifying Application is created by ApplicationSet")
			appName = "cluster1-app"
			Eventually(func(g Gomega) {
				cmd := exec.Command("kubectl", "--context", hubContext,
					"get", "application", appName,
					"-n", argoCDNamespace)
				_, err := utils.Run(cmd)
				g.Expect(err).NotTo(HaveOccurred())
			}).Should(Succeed())

			By("verifying Application is owned by the ApplicationSet")
			Eventually(func(g Gomega) {
				cmd := exec.Command("kubectl", "--context", hubContext,
					"get", "application", appName,
					"-n", argoCDNamespace,
					"-o", "jsonpath={.metadata.ownerReferences[0].kind}/{.metadata.ownerReferences[0].name}")
				output, err := utils.Run(cmd)
				g.Expect(err).NotTo(HaveOccurred())
				g.Expect(output).To(Equal("ApplicationSet/" + appSetName))
			}).Should(Succeed())

			By("verifying Application destination.name is set to agent cluster name")
			Eventually(func(g Gomega) {
				cmd := exec.Command("kubectl", "--context", hubContext,
					"get", "application", appName,
					"-n", argoCDNamespace,
					"-o", "jsonpath={.spec.destination.name}")
				output, err := utils.Run(cmd)
				g.Expect(err).NotTo(HaveOccurred())
				g.Expect(output).To(Equal("cluster1"))
			}).Should(Succeed())

			fmt.Fprintf(GinkgoWriter, "Application %s created by ApplicationSet %s in %s namespace\n", appName, appSetName, argoCDNamespace)
		})

		It("should sync Application to spoke cluster via argocd-agent", func() {
		By("verifying Application synced to spoke cluster argocd namespace")
		Eventually(func(g Gomega) {
			cmd := exec.Command("kubectl", "--context", cluster1Context,
				"get", "application", appName,
				"-n", argoCDNamespace,
				"-o", "jsonpath={.metadata.name}")
			output, err := utils.Run(cmd)
			g.Expect(err).NotTo(HaveOccurred())
			g.Expect(output).To(Equal(appName))
		}, 3*time.Minute, 5*time.Second).Should(Succeed())

		By("verifying Application sync status on spoke")
		var spokeSyncStatus, spokeHealthStatus string
		Eventually(func(g Gomega) {
			cmd := exec.Command("kubectl", "--context", cluster1Context,
				"get", "application", appName,
				"-n", argoCDNamespace,
				"-o", "jsonpath={.status.sync.status}")
			output, err := utils.Run(cmd)
			g.Expect(err).NotTo(HaveOccurred())
			g.Expect(output).To(Equal("Synced"))
			spokeSyncStatus = output
		}, 5*time.Minute, 5*time.Second).Should(Succeed(),
			applicationStatus(cluster1Context, argoCDNamespace, appName))

		By("verifying Application health status on spoke")
		Eventually(func(g Gomega) {
			cmd := exec.Command("kubectl", "--context", cluster1Context,
				"get", "application", appName,
				"-n", argoCDNamespace,
				"-o", "jsonpath={.status.health.status}")
			output, err := utils.Run(cmd)
			g.Expect(err).NotTo(HaveOccurred())
			g.Expect(output).To(Equal("Healthy"))
			spokeHealthStatus = output
		}, 5*time.Minute, 5*time.Second).Should(Succeed())

			By(fmt.Sprintf("Spoke status - Sync: %s, Health: %s", spokeSyncStatus, spokeHealthStatus))

		By("verifying Application status on hub matches spoke")
		Eventually(func(g Gomega) {
			cmd := exec.Command("kubectl", "--context", hubContext,
				"get", "application", appName,
				"-n", argoCDNamespace,
				"-o", "jsonpath={.status.sync.status}")
			output, err := utils.Run(cmd)
			g.Expect(err).NotTo(HaveOccurred())
			g.Expect(output).To(Equal("Synced"))
		}, 5*time.Minute, 5*time.Second).Should(Succeed())

		Eventually(func(g Gomega) {
			cmd := exec.Command("kubectl", "--context", hubContext,
				"get", "application", appName,
				"-n", argoCDNamespace,
				"-o", "jsonpath={.status.health.status}")
			output, err := utils.Run(cmd)
			g.Expect(err).NotTo(HaveOccurred())
			g.Expect(output).To(Equal("Healthy"))
		}, 5*time.Minute, 5*time.Second).Should(Succeed())

			By("Hub and Spoke Application status are in sync")
		})

		It("should deploy application resources on spoke", func() {
			By("verifying guestbook namespace is created on spoke")
			Eventually(func(g Gomega) {
				cmd := exec.Command("kubectl", "--context", cluster1Context,
					"get", "namespace", targetNamespace)
				_, err := utils.Run(cmd)
				g.Expect(err).NotTo(HaveOccurred())
			}).Should(Succeed())

			By("verifying guestbook deployment is running on spoke")
			Eventually(func(g Gomega) {
				cmd := exec.Command("kubectl", "--context", cluster1Context,
					"get", "deployment", "guestbook-ui",
					"-n", targetNamespace,
					"-o", "jsonpath={.status.availableReplicas}")
				output, err := utils.Run(cmd)
				g.Expect(err).NotTo(HaveOccurred())
				g.Expect(output).To(Equal("1"))
			}).Should(Succeed())
		})
	})

	Context("Agent Image Sync Control", func() {
		const disableSyncAnnotation = "apps.open-cluster-management.io/disable-agent-image-sync"

		It("should stop following the hub principal image once disabled, and resume once re-enabled", func() {
			By("capturing the hub principal image and confirming the spoke agent currently matches it")
			cmd := exec.Command("kubectl", "--context", hubContext,
				"get", "argocd", "argocd",
				"-n", argoCDNamespace,
				"-o", "jsonpath={.spec.argoCDAgent.principal.image}")
			principalImage, err := utils.Run(cmd)
			Expect(err).NotTo(HaveOccurred())
			Expect(principalImage).NotTo(BeEmpty())

			Eventually(func(g Gomega) {
				cmd := exec.Command("kubectl", "--context", cluster1Context,
					"get", "argocd", "argocd",
					"-n", argoCDNamespace,
					"-o", "jsonpath={.spec.argoCDAgent.agent.image}")
				output, err := utils.Run(cmd)
				g.Expect(err).NotTo(HaveOccurred())
				g.Expect(output).To(Equal(principalImage))
			}).Should(Succeed())

			By("annotating the GitOpsCluster to disable agent image sync")
			cmd = exec.Command("kubectl", "--context", hubContext,
				"annotate", "gitopscluster", "gitops-cluster",
				"-n", argoCDNamespace,
				disableSyncAnnotation+"=true", "--overwrite")
			_, err = utils.Run(cmd)
			Expect(err).NotTo(HaveOccurred())

			By("verifying the spoke ArgoCD CR's agent image field is no longer set")
			Eventually(func(g Gomega) {
				cmd := exec.Command("kubectl", "--context", cluster1Context,
					"get", "argocd", "argocd",
					"-n", argoCDNamespace,
					"-o", "jsonpath={.spec.argoCDAgent.agent.image}")
				output, err := utils.Run(cmd)
				g.Expect(err).NotTo(HaveOccurred())
				g.Expect(output).To(BeEmpty())
			}, 5*time.Minute, 5*time.Second).Should(Succeed())

			By("re-enabling agent image sync")
			cmd = exec.Command("kubectl", "--context", hubContext,
				"annotate", "gitopscluster", "gitops-cluster",
				"-n", argoCDNamespace,
				disableSyncAnnotation+"-")
			_, err = utils.Run(cmd)
			Expect(err).NotTo(HaveOccurred())

			By("verifying the spoke ArgoCD CR's agent image matches the hub principal image again")
			Eventually(func(g Gomega) {
				cmd := exec.Command("kubectl", "--context", cluster1Context,
					"get", "argocd", "argocd",
					"-n", argoCDNamespace,
					"-o", "jsonpath={.spec.argoCDAgent.agent.image}")
				output, err := utils.Run(cmd)
				g.Expect(err).NotTo(HaveOccurred())
				g.Expect(output).To(Equal(principalImage))
			}, 5*time.Minute, 5*time.Second).Should(Succeed())

			fmt.Fprintf(GinkgoWriter, "Agent image sync toggled off and back on, tracking hub principal image %s\n", principalImage)
		})
	})

	Context("Addon Cleanup", func() {
		It("should cleanup addon resources when placement is updated to remove clusters", func() {
			By("recording initial state")
			Eventually(func(g Gomega) {
				cmd := exec.Command("kubectl", "--context", cluster1Context,
					"get", "argocd", "argocd", "-n", argoCDNamespace)
				_, err := utils.Run(cmd)
				g.Expect(err).NotTo(HaveOccurred())
			}, 1*time.Minute, 5*time.Second).Should(Succeed(), "ArgoCD CR should exist before cleanup")

			Eventually(func(g Gomega) {
				cmd := exec.Command("kubectl", "--context", cluster1Context,
					"get", "deployment", "-n", operatorNamespace,
					"-l", "app.kubernetes.io/managed-by=argocd-agent-addon")
				_, err := utils.Run(cmd)
				g.Expect(err).NotTo(HaveOccurred())
			}, 1*time.Minute, 5*time.Second).Should(Succeed(), "Operator deployment should exist before cleanup")

			By("verifying ManagedClusterAddOn exists")
			Eventually(func(g Gomega) {
				cmd := exec.Command("kubectl", "--context", hubContext,
					"get", "managedclusteraddon", "argocd-agent-addon",
					"-n", "cluster1")
				_, err := utils.Run(cmd)
				g.Expect(err).NotTo(HaveOccurred())
			}, 1*time.Minute, 5*time.Second).Should(Succeed())

			By("deleting ApplicationSet before placement change")
			cmd := exec.Command("kubectl", "--context", hubContext,
				"delete", "applicationset", appSetName,
				"-n", argoCDNamespace,
				"--timeout=60s")
			_, _ = utils.Run(cmd)

			By("updating placement to select non-existent cluster to trigger cleanup")
			patchYAML := `{"spec":{"predicates":[{"requiredClusterSelector":{"labelSelector":{"matchLabels":{"non-existent-cluster":"true"}}}}]}}`
			cmd = exec.Command("kubectl", "--context", hubContext,
				"patch", "placement", "placement",
				"-n", argoCDNamespace,
				"--type=merge",
				"-p", patchYAML)
			_, err := utils.Run(cmd)
			Expect(err).NotTo(HaveOccurred())

			By("verifying placement no longer selects cluster1")
			Eventually(func(g Gomega) {
				cmd := exec.Command("kubectl", "--context", hubContext,
					"get", "placement", "placement",
					"-n", argoCDNamespace,
					"-o", "jsonpath={.status.numberOfSelectedClusters}")
				output, err := utils.Run(cmd)
				g.Expect(err).NotTo(HaveOccurred())
				g.Expect(output).To(Equal("0"))
			}, 1*time.Minute, 5*time.Second).Should(Succeed())

			By("waiting for ManagedClusterAddOn to be automatically deleted")
			Eventually(func(g Gomega) {
				cmd := exec.Command("kubectl", "--context", hubContext,
					"get", "managedclusteraddon", "argocd-agent-addon",
					"-n", "cluster1")
				_, err := utils.Run(cmd)
				g.Expect(err).To(HaveOccurred())
			}, 5*time.Minute, 5*time.Second).Should(Succeed())

			By("verifying ArgoCD CR is deleted on spoke cluster")
			Eventually(func(g Gomega) {
				cmd := exec.Command("kubectl", "--context", cluster1Context,
					"get", "argocd", "argocd", "-n", argoCDNamespace)
				_, err := utils.Run(cmd)
				g.Expect(err).To(HaveOccurred())
			}, 3*time.Minute, 5*time.Second).Should(Succeed())

			By("verifying ArgoCD operator deployment is deleted on spoke cluster")
			Eventually(func(g Gomega) {
				cmd := exec.Command("kubectl", "--context", cluster1Context,
					"get", "deployment", "-n", operatorNamespace,
					"-l", "app.kubernetes.io/managed-by=argocd-agent-addon",
					"-o", "jsonpath={.items[*].metadata.name}")
				output, err := utils.Run(cmd)
				g.Expect(err).NotTo(HaveOccurred())
				g.Expect(output).To(BeEmpty())
			}, 2*time.Minute, 5*time.Second).Should(Succeed())
		})
	})
})
