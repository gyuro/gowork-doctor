package doctor

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
)

func runProbes(data workspaceData) []ProbeResult {
	var results []ProbeResult

	goBin, err := findGoBinary()
	if err != nil {
		return []ProbeResult{{
			Command:  "go (discover)",
			ExitCode: 127,
			Status:   "error",
			Stderr:   err.Error(),
		}}
	}

	list := runProbeCmd(data.Root, goBin, "list", "./...")
	list.Command = "go list ./..."
	list.Classification = classifyProbeOutput(list.Stderr + "\n" + list.Stdout)
	results = append(results, list)

	sync := runGoWorkSyncProbe(data, goBin)
	results = append(results, sync)

	return results
}

func runGoWorkSyncProbe(data workspaceData, goBin string) ProbeResult {
	stageDir, skippedReason, err := stageWorkspaceForSync(data)
	if err != nil {
		return ProbeResult{
			Command:  "go work sync (staged copy)",
			ExitCode: 1,
			Status:   "error",
			Stderr:   err.Error(),
		}
	}
	if skippedReason != "" {
		return ProbeResult{
			Command:        "go work sync (staged copy)",
			ExitCode:       0,
			Status:         "skipped",
			Classification: "insufficient-stage-input",
			Stderr:         skippedReason,
		}
	}
	defer os.RemoveAll(stageDir)

	res := runProbeCmd(stageDir, goBin, "work", "sync")
	res.Command = "go work sync (staged copy)"
	res.Classification = classifyProbeOutput(res.Stderr + "\n" + res.Stdout)
	return res
}

func stageWorkspaceForSync(data workspaceData) (stageDir string, skippedReason string, err error) {
	stageDir, err = os.MkdirTemp("", "gowork-doctor-stage-")
	if err != nil {
		return "", "", fmt.Errorf("create temp dir: %w", err)
	}

	workFile := filepath.Join(data.Root, "go.work")
	if err := copyFile(workFile, filepath.Join(stageDir, "go.work")); err != nil {
		return "", "", fmt.Errorf("copy go.work: %w", err)
	}

	var stagedModules int
	var skipped []string

	for _, use := range data.Uses {
		if !use.Exists || !use.HasGoMod {
			skipped = append(skipped, fmt.Sprintf("skip use %s: missing dir or go.mod", use.DeclaredPath))
			continue
		}

		rel, relErr := filepath.Rel(data.Root, use.AbsPath)
		if relErr != nil || strings.HasPrefix(rel, "..") {
			skipped = append(skipped, fmt.Sprintf("skip use %s: outside workspace root", use.DeclaredPath))
			continue
		}

		dstDir := filepath.Join(stageDir, rel)
		if err := os.MkdirAll(dstDir, 0o755); err != nil {
			return "", "", fmt.Errorf("mkdir stage module dir: %w", err)
		}

		if err := copyFile(filepath.Join(use.AbsPath, "go.mod"), filepath.Join(dstDir, "go.mod")); err != nil {
			return "", "", fmt.Errorf("copy staged go.mod for %s: %w", use.AbsPath, err)
		}
		_ = copyFile(filepath.Join(use.AbsPath, "go.sum"), filepath.Join(dstDir, "go.sum"))
		stagedModules++
	}

	if stagedModules == 0 {
		sort.Strings(skipped)
		return "", strings.Join(skipped, "; "), nil
	}

	return stageDir, "", nil
}

func runProbeCmd(cwd, name string, args ...string) ProbeResult {
	cmd := exec.Command(name, args...)
	cmd.Dir = cwd

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	exitCode := 0
	status := "ok"
	if err != nil {
		status = "error"
		exitCode = exitCodeFromErr(err)
	}

	return ProbeResult{
		ExitCode: exitCode,
		Status:   status,
		Stdout:   trimOutput(stdout.String()),
		Stderr:   trimOutput(stderr.String()),
	}
}

func exitCodeFromErr(err error) int {
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		return exitErr.ExitCode()
	}
	return 1
}

func trimOutput(s string) string {
	s = strings.TrimSpace(s)
	if len(s) <= 4000 {
		return s
	}
	return s[:4000] + "...<truncated>"
}

func classifyProbeOutput(out string) string {
	text := strings.ToLower(out)
	if strings.TrimSpace(text) == "" {
		return "clean"
	}

	switch {
	case strings.Contains(text, "go.work") && strings.Contains(text, "parse"):
		return "workspace-parse-error"
	case strings.Contains(text, "outside module") || strings.Contains(text, "outside workspace"):
		return "workspace-boundary-error"
	case strings.Contains(text, "cannot find module") || strings.Contains(text, "no required module provides"):
		return "missing-module"
	case strings.Contains(text, "replace") && strings.Contains(text, "conflict"):
		return "replace-conflict"
	case strings.Contains(text, "permission denied"):
		return "filesystem-permission"
	default:
		return "generic-error"
	}
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}

	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()

	if _, err := out.ReadFrom(in); err != nil {
		return err
	}

	return out.Close()
}
