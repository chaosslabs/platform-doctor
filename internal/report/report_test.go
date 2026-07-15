package report_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/chaosslabs/platform-doctor/internal/checks"
	"github.com/chaosslabs/platform-doctor/internal/report"
	"github.com/chaosslabs/platform-doctor/internal/scan"
)

func TestWriteMarkdownIncludesScoreAndNextSteps(t *testing.T) {
	result := scan.Report{
		TargetPath: "/repo",
		Score:      80,
		Summary:    scan.Summary{Critical: 1, Total: 1},
		Findings: []checks.Finding{{
			ID:             "docs-missing-rollback",
			Title:          "No rollback instructions found",
			Severity:       checks.SeverityCritical,
			Category:       checks.CategoryReliability,
			Detail:         "No rollback doc.",
			Recommendation: "Document rollback.",
		}},
	}

	var buf bytes.Buffer
	if err := report.Write(&buf, report.FormatMarkdown, result); err != nil {
		t.Fatalf("write markdown: %v", err)
	}
	output := buf.String()
	for _, want := range []string{"Platform Doctor Score: 80/100", "No rollback instructions found", "## Next 7 Days", "Document rollback."} {
		if !strings.Contains(output, want) {
			t.Fatalf("expected markdown to contain %q, got:\n%s", want, output)
		}
	}
}
