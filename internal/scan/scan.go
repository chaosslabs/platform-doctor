package scan

import (
	"context"
	"os"
	"path/filepath"
	"sort"
	"time"

	"github.com/chaosslabs/platform-doctor/internal/checks"
)

type Report struct {
	Tool       string           `json:"tool"`
	Version    string           `json:"version"`
	ScannedAt  time.Time        `json:"scanned_at"`
	TargetPath string           `json:"target_path"`
	Score      int              `json:"score"`
	Findings   []checks.Finding `json:"findings"`
	Summary    Summary          `json:"summary"`
}

type Summary struct {
	Critical int `json:"critical"`
	High     int `json:"high"`
	Medium   int `json:"medium"`
	Low      int `json:"low"`
	Total    int `json:"total"`
}

func Run(ctx context.Context, root string, registry checks.Registry) (Report, error) {
	abs, err := filepath.Abs(root)
	if err != nil {
		return Report{}, err
	}
	info, err := os.Stat(abs)
	if err != nil {
		return Report{}, err
	}
	if !info.IsDir() {
		return Report{}, &NotDirectoryError{Path: abs}
	}

	findings, err := registry.Check(ctx, checks.Target{Root: abs})
	if err != nil {
		return Report{}, err
	}
	sortFindings(findings)

	summary := summarize(findings)
	return Report{
		Tool:       "platform-doctor",
		Version:    "0.1.0",
		ScannedAt:  time.Now().UTC(),
		TargetPath: abs,
		Score:      score(summary),
		Findings:   findings,
		Summary:    summary,
	}, nil
}

type NotDirectoryError struct {
	Path string
}

func (e *NotDirectoryError) Error() string {
	return e.Path + " is not a directory"
}

func summarize(findings []checks.Finding) Summary {
	summary := Summary{Total: len(findings)}
	for _, finding := range findings {
		switch finding.Severity {
		case checks.SeverityCritical:
			summary.Critical++
		case checks.SeverityHigh:
			summary.High++
		case checks.SeverityMedium:
			summary.Medium++
		case checks.SeverityLow:
			summary.Low++
		}
	}
	return summary
}

func score(summary Summary) int {
	value := 100
	value -= summary.Critical * 20
	value -= summary.High * 12
	value -= summary.Medium * 7
	value -= summary.Low * 3
	if value < 0 {
		return 0
	}
	return value
}

func sortFindings(findings []checks.Finding) {
	sort.SliceStable(findings, func(i, j int) bool {
		left := severityRank(findings[i].Severity)
		right := severityRank(findings[j].Severity)
		if left != right {
			return left < right
		}
		if findings[i].Category != findings[j].Category {
			return findings[i].Category < findings[j].Category
		}
		if findings[i].Path != findings[j].Path {
			return findings[i].Path < findings[j].Path
		}
		return findings[i].ID < findings[j].ID
	})
}

func severityRank(severity checks.Severity) int {
	switch severity {
	case checks.SeverityCritical:
		return 0
	case checks.SeverityHigh:
		return 1
	case checks.SeverityMedium:
		return 2
	case checks.SeverityLow:
		return 3
	default:
		return 4
	}
}
