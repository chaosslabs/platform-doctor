package report

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/chaosslabs/platform-doctor/internal/checks"
	"github.com/chaosslabs/platform-doctor/internal/scan"
)

type Format string

const (
	FormatMarkdown Format = "markdown"
	FormatJSON     Format = "json"
)

func Write(w io.Writer, format Format, report scan.Report) error {
	switch format {
	case FormatMarkdown:
		return WriteMarkdown(w, report)
	case FormatJSON:
		encoder := json.NewEncoder(w)
		encoder.SetIndent("", "  ")
		return encoder.Encode(report)
	default:
		return fmt.Errorf("unsupported report format %q", format)
	}
}

func WriteMarkdown(w io.Writer, report scan.Report) error {
	_, err := fmt.Fprintf(w, "# Platform Doctor Report\n\n")
	if err != nil {
		return err
	}
	writeLine(w, "Platform Doctor Score: %d/100", report.Score)
	writeLine(w, "")
	writeLine(w, "- Target: `%s`", report.TargetPath)
	writeLine(w, "- Findings: %d critical, %d high, %d medium, %d low", report.Summary.Critical, report.Summary.High, report.Summary.Medium, report.Summary.Low)
	writeLine(w, "")

	if len(report.Findings) == 0 {
		writeLine(w, "No platform health findings detected. Keep going.")
		return nil
	}

	for _, severity := range []checks.Severity{checks.SeverityCritical, checks.SeverityHigh, checks.SeverityMedium, checks.SeverityLow} {
		group := filterBySeverity(report.Findings, severity)
		if len(group) == 0 {
			continue
		}
		writeLine(w, "## %s", strings.Title(string(severity)))
		writeLine(w, "")
		for _, finding := range group {
			writeFinding(w, finding)
		}
	}

	writeLine(w, "## Next 7 Days")
	writeLine(w, "")
	for i, finding := range topFindings(report.Findings, 5) {
		writeLine(w, "%d. %s", i+1, finding.Recommendation)
	}
	return nil
}

func writeFinding(w io.Writer, finding checks.Finding) {
	writeLine(w, "### %s", finding.Title)
	writeLine(w, "")
	writeLine(w, "- Category: `%s`", finding.Category)
	if finding.Path != "" {
		writeLine(w, "- File: `%s`", finding.Path)
	}
	writeLine(w, "- Detail: %s", finding.Detail)
	writeLine(w, "- Next step: %s", finding.Recommendation)
	writeLine(w, "")
}

func writeLine(w io.Writer, format string, args ...any) {
	_, _ = fmt.Fprintf(w, format+"\n", args...)
}

func filterBySeverity(findings []checks.Finding, severity checks.Severity) []checks.Finding {
	var result []checks.Finding
	for _, finding := range findings {
		if finding.Severity == severity {
			result = append(result, finding)
		}
	}
	return result
}

func topFindings(findings []checks.Finding, limit int) []checks.Finding {
	if len(findings) <= limit {
		return findings
	}
	return findings[:limit]
}
