package checks

import (
	"context"
	"io/fs"
	"strings"
)

type DockerUserChecker struct{}

func (DockerUserChecker) Name() string {
	return "dockerfile-non-root-user"
}

func (DockerUserChecker) Check(ctx context.Context, target Target) ([]Finding, error) {
	var findings []Finding
	err := WalkFiles(target.Root, func(path string, d fs.DirEntry) error {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}
		name := d.Name()
		if name != "Dockerfile" && !strings.HasPrefix(name, "Dockerfile.") {
			return nil
		}

		content, err := ReadText(path)
		if err != nil {
			return err
		}
		rel := RelativePath(target.Root, path)
		user := lastDockerUser(content)
		if user == "" {
			findings = append(findings, Finding{
				ID:             "dockerfile-missing-user",
				Title:          "Dockerfile does not set a non-root USER",
				Severity:       SeverityHigh,
				Category:       CategorySecurity,
				Path:           rel,
				Detail:         "Containers run as root unless the image sets a safer `USER` or the runtime overrides it.",
				Recommendation: "Create an application user and add `USER <name>` near the end of the Dockerfile.",
			})
			return nil
		}
		if user == "root" || user == "0" || strings.HasPrefix(user, "0:") || strings.HasPrefix(user, "root:") {
			findings = append(findings, Finding{
				ID:             "dockerfile-root-user",
				Title:          "Dockerfile explicitly runs as root",
				Severity:       SeverityCritical,
				Category:       CategorySecurity,
				Path:           rel,
				Detail:         "The final Dockerfile stage sets `USER` to root, increasing the blast radius of a container escape or app compromise.",
				Recommendation: "Switch the final runtime stage to a least-privileged user.",
			})
		}
		return nil
	})
	return findings, err
}

func lastDockerUser(content string) string {
	var user string
	for _, raw := range strings.Split(content, "\n") {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) >= 2 && strings.EqualFold(fields[0], "USER") {
			user = strings.ToLower(strings.TrimSpace(fields[1]))
		}
	}
	return user
}
