package doctor

import (
	"fmt"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

func Diagnose(opts Options) (Report, error) {
	if opts.RootPath == "" {
		opts.RootPath = "."
	}

	root, err := findWorkspaceRoot(opts.RootPath)
	if err != nil {
		return Report{}, err
	}

	data, err := loadWorkspace(root)
	if err != nil {
		return Report{}, err
	}

	report := Report{
		WorkspaceRoot: data.Root,
		WorkspaceGo:   data.WorkspaceGo,
		GeneratedAt:   time.Now().UTC(),
		Modules:       data.Modules,
		Findings:      analyzeWorkspace(data),
	}

	if opts.RunProbes {
		report.Probes = runProbes(data)
	}

	return report, nil
}

func ExitCode(report Report, failOnWarnings bool) int {
	for _, f := range report.Findings {
		if f.Severity == SeverityError {
			return 1
		}
		if failOnWarnings && f.Severity == SeverityWarning {
			return 1
		}
	}

	for _, p := range report.Probes {
		if p.Status == "error" {
			return 1
		}
	}

	return 0
}

func RenderHuman(report Report) string {
	var b strings.Builder

	fmt.Fprintf(&b, "gowork-doctor\n")
	fmt.Fprintf(&b, "Workspace: %s\n", report.WorkspaceRoot)
	if report.WorkspaceGo != "" {
		fmt.Fprintf(&b, "go.work version: %s\n", report.WorkspaceGo)
	}
	fmt.Fprintf(&b, "Modules: %d\n\n", len(report.Modules))

	if len(report.Modules) > 0 {
		for _, m := range report.Modules {
			rel := m.Dir
			if r, err := filepath.Rel(report.WorkspaceRoot, m.Dir); err == nil {
				rel = r
			}
			fmt.Fprintf(&b, "- %s", m.ModulePath)
			if m.GoVersion != "" {
				fmt.Fprintf(&b, " (go %s)", m.GoVersion)
			}
			fmt.Fprintf(&b, " @ %s\n", rel)
		}
		b.WriteString("\n")
	}

	if len(report.Findings) == 0 {
		b.WriteString("Findings: none (healthy)\n")
	} else {
		b.WriteString("Findings:\n")
		for _, f := range report.Findings {
			fmt.Fprintf(&b, "- [%s] %s: %s\n", strings.ToUpper(string(f.Severity)), f.Code, f.Message)
			if len(f.Context) > 0 {
				keys := make([]string, 0, len(f.Context))
				for k := range f.Context {
					keys = append(keys, k)
				}
				sort.Strings(keys)
				for _, k := range keys {
					fmt.Fprintf(&b, "    %s: %s\n", k, f.Context[k])
				}
			}
		}
	}

	if len(report.Probes) > 0 {
		b.WriteString("\nProbes:\n")
		for _, p := range report.Probes {
			fmt.Fprintf(&b, "- %s -> %s (exit=%d", p.Command, p.Status, p.ExitCode)
			if p.Classification != "" {
				fmt.Fprintf(&b, ", class=%s", p.Classification)
			}
			b.WriteString(")\n")
			if p.Stderr != "" {
				fmt.Fprintf(&b, "    stderr: %s\n", oneLine(p.Stderr))
			}
		}
	}

	return b.String()
}

func oneLine(s string) string {
	s = strings.TrimSpace(s)
	s = strings.ReplaceAll(s, "\n", " | ")
	if len(s) > 300 {
		return s[:300] + "..."
	}
	return s
}
