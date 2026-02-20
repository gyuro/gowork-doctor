package doctor

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
)

type workspaceData struct {
	Root        string
	WorkspaceGo string
	Uses        []workspaceUse
	Modules     []ModuleInfo
	Replaces    []Replace
}

type workspaceUse struct {
	DeclaredPath string
	AbsPath      string
	Exists       bool
	HasGoMod     bool
}

type goWorkJSON struct {
	Go  string `json:"Go"`
	Use []struct {
		DiskPath string `json:"DiskPath"`
	} `json:"Use"`
	Replace []struct {
		Old goModRef `json:"Old"`
		New goModRef `json:"New"`
	} `json:"Replace"`
}

type goModJSON struct {
	Module struct {
		Path string `json:"Path"`
	} `json:"Module"`
	Go      string `json:"Go"`
	Replace []struct {
		Old goModRef `json:"Old"`
		New goModRef `json:"New"`
	} `json:"Replace"`
}

type goModRef struct {
	Path    string `json:"Path"`
	Version string `json:"Version"`
}

func findWorkspaceRoot(start string) (string, error) {
	abs, err := filepath.Abs(start)
	if err != nil {
		return "", fmt.Errorf("resolve start path: %w", err)
	}

	info, err := os.Stat(abs)
	if err != nil {
		return "", fmt.Errorf("stat start path: %w", err)
	}
	if !info.IsDir() {
		abs = filepath.Dir(abs)
	}

	cur := abs
	for {
		candidate := filepath.Join(cur, "go.work")
		if _, err := os.Stat(candidate); err == nil {
			return cur, nil
		}

		parent := filepath.Dir(cur)
		if parent == cur {
			break
		}
		cur = parent
	}

	return "", errors.New("go.work not found in current path or parents")
}

func loadWorkspace(root string) (workspaceData, error) {
	work, err := readGoWorkJSON(root)
	if err != nil {
		return workspaceData{}, err
	}

	data := workspaceData{
		Root:        root,
		WorkspaceGo: work.Go,
		Replaces:    convertReplaces(work.Replace, "go.work"),
	}

	for _, u := range work.Use {
		abs := u.DiskPath
		if !filepath.IsAbs(abs) {
			abs = filepath.Join(root, u.DiskPath)
		}
		abs = filepath.Clean(abs)

		use := workspaceUse{DeclaredPath: u.DiskPath, AbsPath: abs}
		if st, err := os.Stat(abs); err == nil && st.IsDir() {
			use.Exists = true
			if _, err := os.Stat(filepath.Join(abs, "go.mod")); err == nil {
				use.HasGoMod = true
			}
		}
		data.Uses = append(data.Uses, use)
	}

	for _, use := range data.Uses {
		if !use.Exists || !use.HasGoMod {
			continue
		}

		module, err := readGoModJSON(use.AbsPath)
		if err != nil {
			return workspaceData{}, fmt.Errorf("read go.mod for %s: %w", use.AbsPath, err)
		}

		entry := ModuleInfo{
			Dir:        use.AbsPath,
			ModulePath: module.Module.Path,
			GoVersion:  module.Go,
			Replaces:   convertReplaces(module.Replace, use.AbsPath),
		}
		data.Modules = append(data.Modules, entry)
	}

	sort.Slice(data.Modules, func(i, j int) bool {
		return data.Modules[i].Dir < data.Modules[j].Dir
	})

	return data, nil
}

func convertReplaces(in []struct {
	Old goModRef `json:"Old"`
	New goModRef `json:"New"`
}, source string) []Replace {
	out := make([]Replace, 0, len(in))
	for _, r := range in {
		out = append(out, Replace{
			OldPath:    r.Old.Path,
			OldVersion: r.Old.Version,
			NewPath:    r.New.Path,
			NewVersion: r.New.Version,
			Source:     source,
		})
	}
	return out
}

func readGoWorkJSON(root string) (goWorkJSON, error) {
	var out goWorkJSON
	if err := runGoJSON(root, &out, "work", "edit", "-json"); err != nil {
		return goWorkJSON{}, fmt.Errorf("go work edit -json failed: %w", err)
	}
	return out, nil
}

func readGoModJSON(dir string) (goModJSON, error) {
	var out goModJSON
	if err := runGoJSON(dir, &out, "mod", "edit", "-json"); err != nil {
		return goModJSON{}, fmt.Errorf("go mod edit -json failed: %w", err)
	}
	return out, nil
}

func runGoJSON(cwd string, target any, args ...string) error {
	goBin, err := findGoBinary()
	if err != nil {
		return err
	}

	cmd := exec.Command(goBin, args...)
	cmd.Dir = cwd
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("%w; stderr=%s", err, strings.TrimSpace(stderr.String()))
	}

	if err := json.Unmarshal(stdout.Bytes(), target); err != nil {
		return fmt.Errorf("parse go json output: %w", err)
	}

	return nil
}

func findGoBinary() (string, error) {
	if p, err := exec.LookPath("go"); err == nil {
		return p, nil
	}

	candidate := filepath.Join(runtime.GOROOT(), "bin", "go")
	if _, err := os.Stat(candidate); err == nil {
		return candidate, nil
	}

	return "", errors.New("go binary not found in PATH and GOROOT/bin")
}
