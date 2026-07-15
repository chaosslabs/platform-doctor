package checks

import (
	"context"
	"io/fs"
	"path/filepath"
	"regexp"
	"strings"
)

type GitHubActionsPermissionsChecker struct{}

func (GitHubActionsPermissionsChecker) Name() string {
	return "github-actions-permissions"
}

func (GitHubActionsPermissionsChecker) Check(ctx context.Context, target Target) ([]Finding, error) {
	workflowRoot := filepath.Join(target.Root, ".github", "workflows")
	var findings []Finding

	err := WalkFiles(workflowRoot, func(path string, _ fs.DirEntry) error {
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
		normalized := stripYAMLComments(content)
		lower := strings.ToLower(normalized)

		if !strings.Contains(lower, "permissions:") {
			findings = append(findings, Finding{
				ID:             "github-actions-missing-permissions",
				Title:          "GitHub Actions workflow does not set explicit permissions",
				Severity:       SeverityHigh,
				Category:       CategorySecurity,
				Path:           rel,
				Detail:         "Workflows without explicit permissions inherit GitHub's defaults, which can be broader than the job needs.",
				Recommendation: "Add a top-level `permissions:` block with the narrowest required scopes, such as `contents: read` by default.",
			})
			return nil
		}

		if regexp.MustCompile(`(?m)^\s*permissions:\s*write-all\s*$`).MatchString(lower) {
			findings = append(findings, Finding{
				ID:             "github-actions-write-all",
				Title:          "GitHub Actions workflow grants write-all permissions",
				Severity:       SeverityCritical,
				Category:       CategorySecurity,
				Path:           rel,
				Detail:         "`permissions: write-all` grants every available token scope write access for the workflow.",
				Recommendation: "Replace `write-all` with explicit read/write scopes required by each job.",
			})
		}

		if hasBroadWritePermission(lower) {
			findings = append(findings, Finding{
				ID:             "github-actions-broad-write",
				Title:          "GitHub Actions workflow includes broad write permissions",
				Severity:       SeverityHigh,
				Category:       CategorySecurity,
				Path:           rel,
				Detail:         "The workflow grants write access to sensitive repository scopes. That may be needed for deploys, but it should be intentional.",
				Recommendation: "Move write scopes to the narrowest job that needs them, and keep the default workflow permissions read-only.",
			})
		}
		return nil
	})
	if err != nil && !isMissingPath(err) {
		return nil, err
	}
	return findings, nil
}

func hasBroadWritePermission(content string) bool {
	writeScope := regexp.MustCompile(`(?m)^\s*(actions|checks|contents|deployments|issues|packages|pull-requests|repository-projects|security-events|statuses):\s*write\s*$`)
	return writeScope.MatchString(content)
}

func stripYAMLComments(content string) string {
	lines := strings.Split(content, "\n")
	for i, line := range lines {
		if idx := strings.Index(line, "#"); idx >= 0 {
			lines[i] = line[:idx]
		}
	}
	return strings.Join(lines, "\n")
}
