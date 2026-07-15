package scan_test

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/chaosslabs/platform-doctor/internal/checks"
	"github.com/chaosslabs/platform-doctor/internal/scan"
)

func TestRunFindsRisksInRiskyRepo(t *testing.T) {
	report, err := scan.Run(context.Background(), fixturePath(t, "risky-repo"), checks.DefaultRegistry())
	if err != nil {
		t.Fatalf("scan failed: %v", err)
	}

	if report.Score >= 100 {
		t.Fatalf("expected risky repo score below 100, got %d", report.Score)
	}
	if report.Summary.Critical == 0 {
		t.Fatalf("expected critical findings, got %#v", report.Summary)
	}

	assertFinding(t, report.Findings, "github-actions-write-all")
	assertFinding(t, report.Findings, "dockerfile-missing-user")
	assertFinding(t, report.Findings, "kubernetes-missing-resources")
	assertFinding(t, report.Findings, "docs-missing-rollback")
	assertFinding(t, report.Findings, "docs-missing-cost-guardrails")
}

func TestRunLeavesHealthyRepoClean(t *testing.T) {
	report, err := scan.Run(context.Background(), fixturePath(t, "healthy-repo"), checks.DefaultRegistry())
	if err != nil {
		t.Fatalf("scan failed: %v", err)
	}

	if report.Score != 100 {
		t.Fatalf("expected healthy repo score 100, got %d with findings %#v", report.Score, report.Findings)
	}
	if report.Summary.Total != 0 {
		t.Fatalf("expected no findings, got %#v", report.Findings)
	}
}

func fixturePath(t *testing.T, name string) string {
	t.Helper()
	return filepath.Join("..", "..", "testdata", name)
}

func assertFinding(t *testing.T, findings []checks.Finding, id string) {
	t.Helper()
	for _, finding := range findings {
		if finding.ID == id {
			return
		}
	}
	t.Fatalf("expected finding %q in %#v", id, findings)
}
