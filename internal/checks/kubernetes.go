package checks

import (
	"context"
	"io/fs"
	"regexp"
	"strings"
)

type KubernetesResourcesChecker struct{}

func (KubernetesResourcesChecker) Name() string {
	return "kubernetes-resource-requests-limits"
}

func (KubernetesResourcesChecker) Check(ctx context.Context, target Target) ([]Finding, error) {
	var findings []Finding
	err := WalkFiles(target.Root, func(path string, _ fs.DirEntry) error {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}
		if !IsYAML(path) {
			return nil
		}
		content, err := ReadText(path)
		if err != nil {
			return err
		}
		rel := RelativePath(target.Root, path)
		for _, doc := range splitYAMLDocuments(content) {
			if !looksLikeKubernetesWorkload(doc) {
				continue
			}
			name := kubernetesName(doc)
			label := "Kubernetes workload"
			if name != "" {
				label = "Kubernetes workload `" + name + "`"
			}
			lower := strings.ToLower(stripYAMLComments(doc))
			if !strings.Contains(lower, "resources:") {
				findings = append(findings, Finding{
					ID:             "kubernetes-missing-resources",
					Title:          label + " does not define resource requests or limits",
					Severity:       SeverityHigh,
					Category:       CategoryCost,
					Path:           rel,
					Detail:         "Workloads without resource requests and limits are harder to schedule safely and can create noisy-neighbor or runaway cost problems.",
					Recommendation: "Set CPU and memory `requests` and `limits` for every application container.",
				})
				continue
			}
			if !strings.Contains(lower, "requests:") || !strings.Contains(lower, "limits:") {
				findings = append(findings, Finding{
					ID:             "kubernetes-partial-resources",
					Title:          label + " has incomplete resource guardrails",
					Severity:       SeverityMedium,
					Category:       CategoryCost,
					Path:           rel,
					Detail:         "The manifest has a `resources` block, but it does not include both `requests` and `limits`.",
					Recommendation: "Define both `requests` and `limits` for CPU and memory so schedulers and cost controls have clear bounds.",
				})
			}
		}
		return nil
	})
	return findings, err
}

func splitYAMLDocuments(content string) []string {
	return regexp.MustCompile(`(?m)^---\s*$`).Split(content, -1)
}

func looksLikeKubernetesWorkload(content string) bool {
	lower := strings.ToLower(stripYAMLComments(content))
	if !strings.Contains(lower, "apiversion:") || !strings.Contains(lower, "kind:") {
		return false
	}
	workloadKinds := []string{
		"kind: deployment",
		"kind: statefulset",
		"kind: daemonset",
		"kind: replicaset",
		"kind: job",
		"kind: cronjob",
		"kind: pod",
	}
	for _, kind := range workloadKinds {
		if strings.Contains(lower, kind) && strings.Contains(lower, "containers:") {
			return true
		}
	}
	return false
}

func kubernetesName(content string) string {
	re := regexp.MustCompile(`(?m)^\s*name:\s*["']?([A-Za-z0-9._-]+)["']?\s*$`)
	match := re.FindStringSubmatch(content)
	if len(match) == 2 {
		return match[1]
	}
	return ""
}
