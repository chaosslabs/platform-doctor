package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/chaosslabs/platform-doctor/internal/checks"
	"github.com/chaosslabs/platform-doctor/internal/report"
	"github.com/chaosslabs/platform-doctor/internal/scan"
)

type scanOptions struct {
	path   string
	output string
	format report.Format
}

func Run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 || args[0] == "help" || args[0] == "--help" || args[0] == "-h" {
		printUsage(stdout)
		return 0
	}

	switch args[0] {
	case "scan":
		return runScan(args[1:], stdout, stderr)
	default:
		fmt.Fprintf(stderr, "unknown command %q\n\n", args[0])
		printUsage(stderr)
		return 2
	}
}

func runScan(args []string, stdout, stderr io.Writer) int {
	options, err := parseScanArgs(args)
	if err != nil {
		fmt.Fprintf(stderr, "%v\n\n", err)
		printScanUsage(stderr)
		return 2
	}

	result, err := scan.Run(context.Background(), options.path, checks.DefaultRegistry())
	if err != nil {
		fmt.Fprintf(stderr, "scan failed: %v\n", err)
		return 1
	}

	var out io.Writer = stdout
	var file *os.File
	if options.output != "-" {
		if err := os.MkdirAll(filepath.Dir(options.output), 0o755); err != nil {
			fmt.Fprintf(stderr, "could not create output directory: %v\n", err)
			return 1
		}
		file, err = os.Create(options.output)
		if err != nil {
			fmt.Fprintf(stderr, "could not create report: %v\n", err)
			return 1
		}
		defer file.Close()
		out = file
	}

	if err := report.Write(out, options.format, result); err != nil {
		fmt.Fprintf(stderr, "could not write report: %v\n", err)
		return 1
	}

	if options.output != "-" {
		fmt.Fprintf(stdout, "Wrote %s report to %s\n", options.format, options.output)
	}
	if result.Summary.Critical > 0 {
		fmt.Fprintf(stderr, "platform-doctor found %d critical finding(s)\n", result.Summary.Critical)
		return 1
	}
	return 0
}

func parseScanArgs(args []string) (scanOptions, error) {
	options := scanOptions{
		output: "platform-doctor-report.md",
		format: report.FormatMarkdown,
	}
	var paths []string
	formatWasSet := false

	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch arg {
		case "--help", "-h":
			return scanOptions{}, errors.New("scan usage")
		case "--output", "-o":
			i++
			if i >= len(args) {
				return scanOptions{}, errors.New("--output requires a path")
			}
			options.output = args[i]
		case "--format", "-f":
			i++
			if i >= len(args) {
				return scanOptions{}, errors.New("--format requires markdown or json")
			}
			format, err := parseFormat(args[i])
			if err != nil {
				return scanOptions{}, err
			}
			options.format = format
			formatWasSet = true
		case "--json":
			options.format = report.FormatJSON
			formatWasSet = true
		default:
			if strings.HasPrefix(arg, "-") {
				return scanOptions{}, fmt.Errorf("unknown flag %q", arg)
			}
			paths = append(paths, arg)
		}
	}

	if len(paths) != 1 {
		return scanOptions{}, fmt.Errorf("scan expects exactly one repository path, got %d", len(paths))
	}
	options.path = paths[0]
	if !formatWasSet && strings.EqualFold(filepath.Ext(options.output), ".json") {
		options.format = report.FormatJSON
	}
	return options, nil
}

func parseFormat(value string) (report.Format, error) {
	switch strings.ToLower(value) {
	case "markdown", "md":
		return report.FormatMarkdown, nil
	case "json":
		return report.FormatJSON, nil
	default:
		return "", fmt.Errorf("unsupported format %q; expected markdown or json", value)
	}
}

func printUsage(w io.Writer) {
	fmt.Fprintln(w, "platform-doctor checks a repository for practical platform risks.")
	fmt.Fprintln(w, "")
	printScanUsage(w)
}

func printScanUsage(w io.Writer) {
	fmt.Fprintln(w, "Usage:")
	fmt.Fprintln(w, "  platform-doctor scan /path/to/repo --output platform-doctor-report.md")
	fmt.Fprintln(w, "")
	fmt.Fprintln(w, "Options:")
	fmt.Fprintln(w, "  -o, --output PATH     Write report to PATH. Use '-' for stdout. Defaults to platform-doctor-report.md.")
	fmt.Fprintln(w, "  -f, --format FORMAT   Report format: markdown or json. Defaults to markdown.")
	fmt.Fprintln(w, "      --json            Shortcut for --format json.")
}
