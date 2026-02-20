package doctor

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCheckUseTargets(t *testing.T) {
	data := workspaceData{
		Uses: []workspaceUse{
			{DeclaredPath: "./ok", AbsPath: "/tmp/ok", Exists: true, HasGoMod: true},
			{DeclaredPath: "./missing", AbsPath: "/tmp/missing", Exists: false, HasGoMod: false},
			{DeclaredPath: "./nogomod", AbsPath: "/tmp/nogomod", Exists: true, HasGoMod: false},
		},
	}

	findings := checkUseTargets(data)
	if len(findings) != 2 {
		t.Fatalf("expected 2 findings, got %d", len(findings))
	}
}

func TestGoVersionConsistency(t *testing.T) {
	data := workspaceData{
		WorkspaceGo: "1.22",
		Modules: []ModuleInfo{
			{Dir: "/a", ModulePath: "example.com/a", GoVersion: "1.21"},
			{Dir: "/b", ModulePath: "example.com/b", GoVersion: "1.23"},
		},
	}

	findings := checkGoVersionConsistency(data)

	var hasHigher bool
	var hasMixed bool
	for _, f := range findings {
		if f.Code == "MODULE_GO_HIGHER_THAN_WORKSPACE" {
			hasHigher = true
		}
		if f.Code == "MIXED_MODULE_GO_VERSIONS" {
			hasMixed = true
		}
	}

	if !hasHigher {
		t.Fatal("expected MODULE_GO_HIGHER_THAN_WORKSPACE finding")
	}
	if !hasMixed {
		t.Fatal("expected MIXED_MODULE_GO_VERSIONS finding")
	}
}

func TestCheckReplaceRules(t *testing.T) {
	root := t.TempDir()

	moduleDir := filepath.Join(root, "mod")
	if err := os.MkdirAll(moduleDir, 0o755); err != nil {
		t.Fatalf("mkdir module dir: %v", err)
	}

	if err := os.MkdirAll(filepath.Join(root, "fork-ok"), 0o755); err != nil {
		t.Fatalf("mkdir fork-ok: %v", err)
	}

	data := workspaceData{
		Root: root,
		Replaces: []Replace{
			{OldPath: "example.com/lib", NewPath: "./fork-a", Source: "go.work"},
			{OldPath: "example.com/lib", NewPath: "./fork-b", Source: "go.work"},
		},
		Modules: []ModuleInfo{
			{
				Dir:        moduleDir,
				ModulePath: "example.com/mod",
				Replaces: []Replace{
					{OldPath: "example.com/lib", NewPath: "../fork-ok", Source: moduleDir},
				},
			},
		},
	}

	findings := checkReplaceRules(data)

	var hasWorkspaceConflict bool
	var hasMissingPath bool
	for _, f := range findings {
		if f.Code == "WORKSPACE_REPLACE_CONFLICT" {
			hasWorkspaceConflict = true
		}
		if f.Code == "LOCAL_REPLACE_TARGET_MISSING" {
			hasMissingPath = true
		}
	}

	if !hasWorkspaceConflict {
		t.Fatal("expected WORKSPACE_REPLACE_CONFLICT")
	}
	if !hasMissingPath {
		t.Fatal("expected LOCAL_REPLACE_TARGET_MISSING")
	}
}

func TestCompareGoVersion(t *testing.T) {
	if got := compareGoVersion("1.22", "1.21"); got <= 0 {
		t.Fatalf("expected 1.22 > 1.21, got %d", got)
	}
	if got := compareGoVersion("1.21", "1.21"); got != 0 {
		t.Fatalf("expected equal versions, got %d", got)
	}
	if got := compareGoVersion("1.20", "1.21"); got >= 0 {
		t.Fatalf("expected 1.20 < 1.21, got %d", got)
	}
}
