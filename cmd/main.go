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

package main

import (
	"crypto/tls"
	"flag"
	"os"
	"time"

	// Import all Kubernetes client auth plugins (e.g. Azure, GCP, OIDC, etc.)
	// to ensure that exec-entrypoint and run can make use of them.
	_ "k8s.io/client-go/plugin/pkg/client/auth"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	rbacv1 "k8s.io/api/rbac/v1"
	apiextensionsv1 "k8s.io/apiextensions-apiserver/pkg/apis/apiextensions/v1"
	"k8s.io/apimachinery/pkg/runtime"
	utilruntime "k8s.io/apimachinery/pkg/util/runtime"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	"k8s.io/client-go/rest"
	"k8s.io/klog/v2"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/cache"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/healthz"
	"sigs.k8s.io/controller-runtime/pkg/log/zap"
	"sigs.k8s.io/controller-runtime/pkg/metrics/filters"
	metricsserver "sigs.k8s.io/controller-runtime/pkg/metrics/server"
	"sigs.k8s.io/controller-runtime/pkg/webhook"

	addonv1alpha1 "open-cluster-management.io/api/addon/v1alpha1"
	clusterv1 "open-cluster-management.io/api/cluster/v1"
	clusterv1beta1 "open-cluster-management.io/api/cluster/v1beta1"
	workv1 "open-cluster-management.io/api/work/v1"

	appsv1alpha1 "open-cluster-management.io/argocd-pull-integration/api/v1alpha1"
	"open-cluster-management.io/argocd-pull-integration/internal/addon"
	basiccontroller "open-cluster-management.io/argocd-pull-integration/internal/basic/application"
	"open-cluster-management.io/argocd-pull-integration/internal/controller"
	// +kubebuilder:scaffold:imports
)

// Set at build time via ldflags from Makefile's ARGOCD_OPERATOR_IMAGE.
// This is the default when ARGOCD_OPERATOR_IMAGE is not set at runtime.
var operatorImage = "quay.io/argoprojlabs/argocd-operator:v0.18.0"

// AddonOptions for addon mode command line flag parsing
type AddonOptions struct {
	SyncInterval                int
	LeaderElectionLeaseDuration time.Duration
	LeaderElectionRenewDeadline time.Duration
	LeaderElectionRetryPeriod   time.Duration
}

var (
	addonOptions = AddonOptions{
		SyncInterval:                60,
		LeaderElectionLeaseDuration: 15 * time.Second,
		LeaderElectionRenewDeadline: 10 * time.Second,
		LeaderElectionRetryPeriod:   2 * time.Second,
	}
)

var (
	scheme                         = runtime.NewScheme()
	setupLog                       = ctrl.Log.WithName("setup")
	metricsAddr                    string
	probeAddr                      string
	enableLeaderElection           bool
	argoCDNamespace                string
	cacheNamespace                 string
	manifestWorkCleanupIntervalMin int
)

func init() {
	utilruntime.Must(clientgoscheme.AddToScheme(scheme))
	utilruntime.Must(addonv1alpha1.AddToScheme(scheme))
	utilruntime.Must(clusterv1.AddToScheme(scheme))
	utilruntime.Must(clusterv1beta1.AddToScheme(scheme))
	utilruntime.Must(workv1.AddToScheme(scheme))
	utilruntime.Must(apiextensionsv1.AddToScheme(scheme))

	utilruntime.Must(appsv1alpha1.AddToScheme(scheme))
	// +kubebuilder:scaffold:scheme
}

// nolint:gocyclo
func main() {
	operatorImage = operatorImageFromEnvironment(operatorImage)

	var mode string
	var metricsCertPath, metricsCertName, metricsCertKey string
	var webhookCertPath, webhookCertName, webhookCertKey string
	var secureMetrics bool
	var enableHTTP2 bool
	var tlsOpts []func(*tls.Config)

	flag.StringVar(&mode, "mode", "controller", "Mode to run: controller, addon, cleanup, or basic")
	flag.StringVar(&metricsAddr, "metrics-bind-address", "0", "The address the metrics endpoint binds to. "+
		"Use :8443 for HTTPS or :8080 for HTTP, or leave as 0 to disable the metrics service.")
	flag.StringVar(&probeAddr, "health-probe-bind-address", ":8081", "The address the probe endpoint binds to.")
	flag.BoolVar(&enableLeaderElection, "leader-elect", false,
		"Enable leader election for controller manager. "+
			"Enabling this will ensure there is only one active controller manager.")
	flag.StringVar(&argoCDNamespace, "argocd-namespace", "argocd", "The namespace where ArgoCD Secrets are created (ManifestWork Pull mode only; --mode=basic).")
	flag.StringVar(&cacheNamespace, "cache-namespace", "", "Limit the controller's cache of namespaced core, RBAC and "+
		"GitOpsCluster objects to this namespace, so it needs no cluster-wide access to Secrets. GitOpsClusters "+
		"outside it are ignored. Empty (the default) watches all namespaces (controller mode only).")
	flag.IntVar(&manifestWorkCleanupIntervalMin, "manifestwork-cleanup-interval", 5, "The interval in minutes for cleaning up orphaned ManifestWorks (ManifestWork Pull mode only; --mode=basic).")
	flag.BoolVar(&secureMetrics, "metrics-secure", true,
		"If set, the metrics endpoint is served securely via HTTPS. Use --metrics-secure=false to use HTTP instead.")
	flag.StringVar(&webhookCertPath, "webhook-cert-path", "", "The directory that contains the webhook certificate.")
	flag.StringVar(&webhookCertName, "webhook-cert-name", "tls.crt", "The name of the webhook certificate file.")
	flag.StringVar(&webhookCertKey, "webhook-cert-key", "tls.key", "The name of the webhook key file.")
	flag.StringVar(&metricsCertPath, "metrics-cert-path", "",
		"The directory that contains the metrics server certificate.")
	flag.StringVar(&metricsCertName, "metrics-cert-name", "tls.crt", "The name of the metrics server certificate file.")
	flag.StringVar(&metricsCertKey, "metrics-cert-key", "tls.key", "The name of the metrics server key file.")
	flag.BoolVar(&enableHTTP2, "enable-http2", false,
		"If set, HTTP/2 will be enabled for the metrics and webhook servers")

	// Addon mode flags
	flag.IntVar(&addonOptions.SyncInterval, "sync-interval", addonOptions.SyncInterval, "The interval of housekeeping in seconds (addon mode only)")
	flag.DurationVar(&addonOptions.LeaderElectionLeaseDuration, "leader-election-lease-duration", addonOptions.LeaderElectionLeaseDuration, "Leader election lease duration (addon mode only)")
	flag.DurationVar(&addonOptions.LeaderElectionRenewDeadline, "leader-election-renew-deadline", addonOptions.LeaderElectionRenewDeadline, "Leader election renew deadline (addon mode only)")
	flag.DurationVar(&addonOptions.LeaderElectionRetryPeriod, "leader-election-retry-period", addonOptions.LeaderElectionRetryPeriod, "Leader election retry period (addon mode only)")

	opts := zap.Options{
		Development: true,
	}
	opts.BindFlags(flag.CommandLine)
	flag.Parse()

	ctrl.SetLogger(zap.New(zap.UseFlagOptions(&opts)))

	// Check if running in addon mode
	if mode == "addon" {
		runAddonMode()
		return
	}

	// Check if running in cleanup mode
	if mode == "cleanup" {
		runCleanupMode()
		return
	}

	// Check if running in ManifestWork Pull mode
	if mode == "basic" {
		runBasicMode()
		return
	}

	// Continue with normal controller mode

	// if the enable-http2 flag is false (the default), http/2 should be disabled
	// due to its vulnerabilities. More specifically, disabling http/2 will
	// prevent from being vulnerable to the HTTP/2 Stream Cancellation and
	// Rapid Reset CVEs. For more information see:
	// - https://github.com/advisories/GHSA-qppj-fm5r-hxr3
	// - https://github.com/advisories/GHSA-4374-p667-p6c8
	disableHTTP2 := func(c *tls.Config) {
		setupLog.Info("disabling http/2")
		c.NextProtos = []string{"http/1.1"}
	}

	if !enableHTTP2 {
		tlsOpts = append(tlsOpts, disableHTTP2)
	}

	// Initial webhook TLS options
	webhookTLSOpts := tlsOpts
	webhookServerOptions := webhook.Options{
		TLSOpts: webhookTLSOpts,
	}

	if len(webhookCertPath) > 0 {
		setupLog.Info("Initializing webhook certificate watcher using provided certificates",
			"webhook-cert-path", webhookCertPath, "webhook-cert-name", webhookCertName, "webhook-cert-key", webhookCertKey)

		webhookServerOptions.CertDir = webhookCertPath
		webhookServerOptions.CertName = webhookCertName
		webhookServerOptions.KeyName = webhookCertKey
	}

	webhookServer := webhook.NewServer(webhookServerOptions)

	metricsServerOptions := metricsserver.Options{
		BindAddress:   metricsAddr,
		SecureServing: secureMetrics,
		TLSOpts:       tlsOpts,
	}

	if secureMetrics {
		metricsServerOptions.FilterProvider = filters.WithAuthenticationAndAuthorization
	}

	if len(metricsCertPath) > 0 {
		setupLog.Info("Initializing metrics certificate watcher using provided certificates",
			"metrics-cert-path", metricsCertPath, "metrics-cert-name", metricsCertName, "metrics-cert-key", metricsCertKey)

		metricsServerOptions.CertDir = metricsCertPath
		metricsServerOptions.CertName = metricsCertName
		metricsServerOptions.KeyName = metricsCertKey
	}

	mgr, err := ctrl.NewManager(ctrl.GetConfigOrDie(), ctrl.Options{
		Scheme:                 scheme,
		Metrics:                metricsServerOptions,
		WebhookServer:          webhookServer,
		HealthProbeBindAddress: probeAddr,
		LeaderElection:         enableLeaderElection,
		LeaderElectionID:       "7310a56a.open-cluster-management.io",
		Cache:                  controllerCacheOptions(cacheNamespace),
	})
	if err != nil {
		setupLog.Error(err, "unable to start manager")
		os.Exit(1)
	}

	if err = (&controller.GitOpsClusterReconciler{
		Client:                     mgr.GetClient(),
		Scheme:                     mgr.GetScheme(),
		Config:                     mgr.GetConfig(),
		ResourceProxyServer:        os.Getenv(controller.ResourceProxyServerEnvVar),
		ResourceProxyTLSServerName: os.Getenv(controller.ResourceProxyTLSServerNameEnvVar),
	}).SetupWithManager(mgr); err != nil {
		setupLog.Error(err, "unable to create controller", "controller", "GitOpsCluster")
		os.Exit(1)
	}
	// +kubebuilder:scaffold:builder

	if err := mgr.AddHealthzCheck("healthz", healthz.Ping); err != nil {
		setupLog.Error(err, "unable to set up health check")
		os.Exit(1)
	}
	if err := mgr.AddReadyzCheck("readyz", healthz.Ping); err != nil {
		setupLog.Error(err, "unable to set up ready check")
		os.Exit(1)
	}

	setupLog.Info("starting manager")
	if err := mgr.Start(ctrl.SetupSignalHandler()); err != nil {
		setupLog.Error(err, "problem running manager")
		os.Exit(1)
	}
}

// operatorImageFromEnvironment retains the compiled default for non-Helm installs.
func operatorImageFromEnvironment(defaultImage string) string {
	if image := os.Getenv(controller.OperatorImageEnvVar); image != "" {
		return image
	}
	return defaultImage
}

// runAddonMode runs the application in addon mode
func runAddonMode() {
	setupLog.Info("Starting in addon mode")

	enableLeaderElection := false
	if _, err := rest.InClusterConfig(); err == nil {
		klog.Info("LeaderElection enabled as running in a cluster")
		enableLeaderElection = true
	} else {
		klog.Info("LeaderElection disabled as not running in a cluster")
	}

	setupLog.Info("Addon mode settings",
		"syncInterval", addonOptions.SyncInterval,
		"leaseDuration", addonOptions.LeaderElectionLeaseDuration,
		"renewDeadline", addonOptions.LeaderElectionRenewDeadline,
		"retryPeriod", addonOptions.LeaderElectionRetryPeriod,
		"operatorImage", operatorImage,
	)

	mgr, err := ctrl.NewManager(ctrl.GetConfigOrDie(), ctrl.Options{
		Scheme: scheme,
		Metrics: metricsserver.Options{
			BindAddress: "0",
		},
		LeaderElection:   enableLeaderElection,
		LeaderElectionID: "argocd-agent-addon-leader.open-cluster-management.io",
		LeaseDuration:    &addonOptions.LeaderElectionLeaseDuration,
		RenewDeadline:    &addonOptions.LeaderElectionRenewDeadline,
		RetryPeriod:      &addonOptions.LeaderElectionRetryPeriod,
	})
	if err != nil {
		setupLog.Error(err, "unable to start addon manager")
		os.Exit(1)
	}

	if err = addon.SetupWithManager(mgr, addonOptions.SyncInterval, operatorImage); err != nil {
		setupLog.Error(err, "unable to create addon controller")
		os.Exit(1)
	}

	setupLog.Info("starting addon manager")
	if err := mgr.Start(ctrl.SetupSignalHandler()); err != nil {
		setupLog.Error(err, "problem running addon manager")
		os.Exit(1)
	}
}

// runCleanupMode runs the application in cleanup mode for pre-delete hook
func runCleanupMode() {
	setupLog.Info("Starting in cleanup mode")

	setupLog.Info("Cleanup mode settings",
		"operatorImage", operatorImage,
	)

	mgr, err := ctrl.NewManager(ctrl.GetConfigOrDie(), ctrl.Options{
		Scheme: scheme,
		Metrics: metricsserver.Options{
			BindAddress: "0",
		},
		LeaderElection: false,
	})
	if err != nil {
		setupLog.Error(err, "unable to start cleanup manager")
		os.Exit(1)
	}

	if err = addon.SetupCleanupWithManager(mgr); err != nil {
		setupLog.Error(err, "unable to create cleanup controller")
		os.Exit(1)
	}

	setupLog.Info("starting cleanup manager")
	if err := mgr.Start(ctrl.SetupSignalHandler()); err != nil {
		setupLog.Error(err, "problem running cleanup manager")
		os.Exit(1)
	}
}

// runBasicMode runs the application in ManifestWork Pull mode
func runBasicMode() {
	setupLog.Info("Starting in ManifestWork Pull mode")

	basicScheme := runtime.NewScheme()
	utilruntime.Must(clientgoscheme.AddToScheme(basicScheme))
	utilruntime.Must(clusterv1.AddToScheme(basicScheme))
	utilruntime.Must(workv1.AddToScheme(basicScheme))

	mgr, err := ctrl.NewManager(ctrl.GetConfigOrDie(), ctrl.Options{
		Scheme: basicScheme,
		Metrics: metricsserver.Options{
			BindAddress: metricsAddr,
		},
		HealthProbeBindAddress: probeAddr,
		LeaderElection:         enableLeaderElection,
		LeaderElectionID:       "ec810684.open-cluster-management.io",
	})
	if err != nil {
		setupLog.Error(err, "unable to start basic manager")
		os.Exit(1)
	}

	if err = (&basiccontroller.ApplicationReconciler{
		Client: mgr.GetClient(),
		Scheme: mgr.GetScheme(),
	}).SetupWithManager(mgr); err != nil {
		setupLog.Error(err, "unable to create controller", "controller", "Application")
		os.Exit(1)
	}

	if err = (&basiccontroller.ApplicationStatusReconciler{
		Client: mgr.GetClient(),
		Scheme: mgr.GetScheme(),
	}).SetupWithManager(mgr); err != nil {
		setupLog.Error(err, "unable to create application status controller", "application status controller", "Application")
		os.Exit(1)
	}

	if err = (&basiccontroller.ClusterReconciler{
		Client:          mgr.GetClient(),
		Scheme:          mgr.GetScheme(),
		ArgoCDNamespace: argoCDNamespace,
	}).SetupWithManager(mgr); err != nil {
		setupLog.Error(err, "unable to create controller", "controller", "ManagedCluster")
		os.Exit(1)
	}

	cleanupInterval := time.Duration(manifestWorkCleanupIntervalMin) * time.Minute
	cleanupController := &basiccontroller.ManifestWorkCleanupReconciler{
		Client:   mgr.GetClient(),
		Scheme:   mgr.GetScheme(),
		Interval: cleanupInterval,
	}
	if err := mgr.Add(cleanupController); err != nil {
		setupLog.Error(err, "unable to add ManifestWork cleanup controller")
		os.Exit(1)
	}
	setupLog.Info("ManifestWork cleanup controller added", "interval", cleanupInterval.String())

	setupLog.Info("starting ManifestWork Pull manager with unstructured Application")
	if err := mgr.Start(ctrl.SetupSignalHandler()); err != nil {
		setupLog.Error(err, "problem running ManifestWork Pull manager")
		os.Exit(1)
	}
}

// controllerCacheOptions scopes the controller's cache to one namespace for the namespaced objects it reads
// and writes there (the GitOpsCluster's namespace: its Secrets, RBAC, Services, Deployments and Placements).
// ManagedClusters, ManifestWorks and add-on objects stay cluster-wide. An empty namespace keeps the default.
func controllerCacheOptions(namespace string) cache.Options {
	if namespace == "" {
		return cache.Options{}
	}
	scoped := cache.ByObject{Namespaces: map[string]cache.Config{namespace: {}}}
	return cache.Options{ByObject: map[client.Object]cache.ByObject{
		&corev1.Secret{}:                    scoped,
		&corev1.ConfigMap{}:                 scoped,
		&corev1.ServiceAccount{}:            scoped,
		&corev1.Service{}:                   scoped,
		&appsv1.Deployment{}:                scoped,
		&rbacv1.Role{}:                      scoped,
		&rbacv1.RoleBinding{}:               scoped,
		&appsv1alpha1.GitOpsCluster{}:       scoped,
		&clusterv1beta1.Placement{}:         scoped,
		&clusterv1beta1.PlacementDecision{}: scoped,
	}}
}
