package checks

import (
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

type Severity string

const (
	SeverityCritical Severity = "critical"
	SeverityHigh     Severity = "high"
	SeverityMedium   Severity = "medium"
	SeverityLow      Severity = "low"
)

type Category string

const (
	CategoryCost        Category = "cost"
	CategoryReliability Category = "reliability"
	CategorySecurity    Category = "security"
	CategoryOperability Category = "operability"
)

type Finding struct {
	ID             string   `json:"id"`
	Title          string   `json:"title"`
	Severity       Severity `json:"severity"`
	Category       Category `json:"category"`
	Path           string   `json:"path,omitempty"`
	Detail         string   `json:"detail"`
	Recommendation string   `json:"recommendation"`
}

type Target struct {
	Root string
}

type Checker interface {
	Name() string
	Check(context.Context, Target) ([]Finding, error)
}

type Registry struct {
	checkers []Checker
}

func NewRegistry(checkers ...Checker) Registry {
	return Registry{checkers: checkers}
}

func DefaultRegistry() Registry {
	return NewRegistry(
		GitHubActionsPermissionsChecker{},
		DockerUserChecker{},
		KubernetesResourcesChecker{},
		RunbookRollbackChecker{},
		CostDocumentationChecker{},
	)
}

func (r Registry) Check(ctx context.Context, target Target) ([]Finding, error) {
	var findings []Finding
	for _, checker := range r.checkers {
		result, err := checker.Check(ctx, target)
		if err != nil {
			return nil, err
		}
		findings = append(findings, result...)
	}
	return findings, nil
}

func WalkFiles(root string, visit func(path string, d fs.DirEntry) error) error {
	return filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if shouldSkipDir(d.Name()) && path != root {
				return filepath.SkipDir
			}
			return nil
		}
		return visit(path, d)
	})
}

func ReadText(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func RelativePath(root, path string) string {
	rel, err := filepath.Rel(root, path)
	if err != nil {
		return path
	}
	return filepath.ToSlash(rel)
}

func IsYAML(path string) bool {
	ext := strings.ToLower(filepath.Ext(path))
	return ext == ".yml" || ext == ".yaml"
}

func IsDoc(path string) bool {
	ext := strings.ToLower(filepath.Ext(path))
	return ext == ".md" || ext == ".mdx" || ext == ".txt" || ext == ".rst"
}

func shouldSkipDir(name string) bool {
	switch name {
	case ".git", ".hg", ".svn", "node_modules", "vendor", ".terraform", ".venv", "venv", "dist", "build", "testdata", "fixtures":
		return true
	default:
		return false
	}
}
