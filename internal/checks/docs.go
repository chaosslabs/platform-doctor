package checks

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

type RunbookRollbackChecker struct{}

func (RunbookRollbackChecker) Name() string {
	return "runbook-rollback-docs"
}

func (RunbookRollbackChecker) Check(ctx context.Context, target Target) ([]Finding, error) {
	docs, err := collectDocs(ctx, target.Root)
	if err != nil {
		return nil, err
	}

	hasRunbook := false
	hasRollback := false
	for _, doc := range docs {
		base := strings.ToLower(filepath.Base(doc.path))
		if strings.Contains(base, "runbook") {
			hasRunbook = true
		}
		if hasAny(doc.content, "rollback", "roll back", "revert deploy", "revert deployment") {
			hasRollback = true
		}
	}

	var findings []Finding
	if !hasRunbook {
		findings = append(findings, Finding{
			ID:             "docs-missing-runbook",
			Title:          "No runbook documentation found",
			Severity:       SeverityMedium,
			Category:       CategoryOperability,
			Detail:         "The repository does not appear to include a RUNBOOK or runbook-style document.",
			Recommendation: "Add a RUNBOOK.md with deploy, debug, ownership, and incident steps.",
		})
	}
	if !hasRollback {
		findings = append(findings, Finding{
			ID:             "docs-missing-rollback",
			Title:          "No rollback instructions found",
			Severity:       SeverityCritical,
			Category:       CategoryReliability,
			Detail:         "A production deploy path should have clear rollback or revert instructions before an incident starts.",
			Recommendation: "Document the exact command or procedure for rolling back a failed deploy.",
		})
	}
	return findings, nil
}

type CostDocumentationChecker struct{}

func (CostDocumentationChecker) Name() string {
	return "cost-budget-docs"
}

func (CostDocumentationChecker) Check(ctx context.Context, target Target) ([]Finding, error) {
	docs, err := collectDocs(ctx, target.Root)
	if err != nil {
		return nil, err
	}

	combined := strings.Builder{}
	for _, doc := range docs {
		combined.WriteString("\n")
		combined.WriteString(doc.content)
	}
	content := strings.ToLower(combined.String())

	hasCostGuardrail := hasAny(content,
		"budget",
		"cost alert",
		"cost alerts",
		"anomaly alert",
		"anomaly alerts",
		"billing alert",
		"billing alerts",
		"spend limit",
		"spend limits",
		"finops",
	)
	if hasCostGuardrail {
		return nil, nil
	}

	return []Finding{{
		ID:             "docs-missing-cost-guardrails",
		Title:          "No budget or cost alert documentation found",
		Severity:       SeverityCritical,
		Category:       CategoryCost,
		Detail:         "The repository does not document cloud budget, billing, anomaly, or spend-limit guardrails.",
		Recommendation: "Add cost guardrail documentation with budget owners, alert thresholds, and the expected response when spend spikes.",
	}}, nil
}

type docFile struct {
	path    string
	content string
}

func collectDocs(ctx context.Context, root string) ([]docFile, error) {
	var docs []docFile
	err := WalkFiles(root, func(path string, _ fs.DirEntry) error {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}
		if !IsDoc(path) {
			return nil
		}
		content, err := ReadText(path)
		if err != nil {
			return err
		}
		docs = append(docs, docFile{path: path, content: content})
		return nil
	})
	if err != nil {
		return nil, err
	}
	return docs, nil
}

func hasAny(content string, needles ...string) bool {
	lower := strings.ToLower(content)
	for _, needle := range needles {
		if strings.Contains(lower, needle) {
			return true
		}
	}
	return false
}

func isMissingPath(err error) bool {
	return errors.Is(err, fs.ErrNotExist) || errors.Is(err, os.ErrNotExist)
}
