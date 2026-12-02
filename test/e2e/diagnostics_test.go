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

	. "github.com/onsi/ginkgo/v2"

	"open-cluster-management.io/argocd-pull-integration/test/utils"
)

// applicationStatus returns a failure description for Eventually that prints the
// Application's status (sync, health, conditions and operationState), so a
// timeout shows why Argo CD didn't sync instead of only the last sync status.
func applicationStatus(kubeContext, namespace, name string) func() string {
	return func() string {
		cmd := exec.Command("kubectl", "--context", kubeContext,
			"get", "application", name,
			"-n", namespace,
			"-o", "jsonpath={.status}")
		output, err := utils.Run(cmd)
		if err != nil {
			return fmt.Sprintf("could not read Application %s/%s status: %v", namespace, name, err)
		}
		return fmt.Sprintf("Application %s/%s status:\n%s", namespace, name, output)
	}
}

// podsAndEvents returns a failure description for Eventually that lists the
// pods and the most recent events in a namespace, so a pod that never reaches
// Running (image pull, scheduling, crash loop) shows its reason.
func podsAndEvents(kubeContext, namespace string) func() string {
	return func() string {
		var b strings.Builder
		pods, err := utils.Run(exec.Command("kubectl", "--context", kubeContext,
			"get", "pods", "-n", namespace, "-o", "wide"))
		if err != nil {
			fmt.Fprintf(&b, "could not list pods in %s: %v\n", namespace, err)
		} else {
			fmt.Fprintf(&b, "pods in %s:\n%s\n", namespace, pods)
		}
		events, err := utils.Run(exec.Command("kubectl", "--context", kubeContext,
			"get", "events", "-n", namespace, "--sort-by=.lastTimestamp"))
		if err != nil {
			fmt.Fprintf(&b, "could not list events in %s: %v\n", namespace, err)
		} else {
			lines := utils.GetNonEmptyLines(events)
			if len(lines) > 30 {
				lines = lines[len(lines)-30:]
			}
			fmt.Fprintf(&b, "last events in %s:\n%s\n", namespace, strings.Join(lines, "\n"))
		}
		return b.String()
	}
}

// requestHardRefresh asks Argo CD to re-read the Application's source and
// compare it again right away, instead of waiting for the next reconciliation
// (3 minutes by default). Errors are only logged: the caller keeps polling.
func requestHardRefresh(kubeContext, namespace, name string) {
	cmd := exec.Command("kubectl", "--context", kubeContext,
		"annotate", "application", name,
		"-n", namespace,
		"argocd.argoproj.io/refresh=hard", "--overwrite")
	if _, err := utils.Run(cmd); err != nil {
		_, _ = fmt.Fprintf(GinkgoWriter, "hard refresh of Application %s/%s failed: %v\n", namespace, name, err)
	}
}
