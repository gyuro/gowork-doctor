package doctor

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"golang.org/x/mod/module"
)

func analyzeWorkspace(data workspaceData) []Finding {
	var findings []Finding

	findings = append(findings, checkUseTargets(data)...)
	findings = append(findings, checkModulePaths(data)...)
	findings = append(findings, checkGoVersionConsistency(data)...)
	findings = append(findings, checkReplaceRules(data)...)

	sort.Slice(findings, func(i, j int) bool {
		if findings[i].Severity != findings[j].Severity {
			return severityRank(findings[i].Severity) > severityRank(findings[j].Severity)
		}
		if findings[i].Code != findings[j].Code {
			return findings[i].Code < findings[j].Code
		}
		return findings[i].Message < findings[j].Message
	})

	return findings
}

func severityRank(s Severity) int {
	switch s {
	case SeverityError:
		return 3
	case SeverityWarning:
		return 2
	default:
		return 1
	}
}

func checkUseTargets(data workspaceData) []Finding {
	var out []Finding
	for _, use := range data.Uses {
		if !use.Exists {
			out = append(out, Finding{
				Code:     "USE_TARGET_NOT_FOUND",
				Severity: SeverityError,
				Message:  fmt.Sprintf("workspace use target does not exist: %s", use.DeclaredPath),
				Context: map[string]string{
					"declaredPath": use.DeclaredPath,
					"resolvedPath": use.AbsPath,
				},
			})
			continue
		}

		if !use.HasGoMod {
			out = append(out, Finding{
				Code:     "USE_TARGET_MISSING_GOMOD",
				Severity: SeverityError,
				Message:  fmt.Sprintf("workspace use target has no go.mod: %s", use.DeclaredPath),
				Context: map[string]string{
					"declaredPath": use.DeclaredPath,
					"resolvedPath": use.AbsPath,
				},
			})
		}
	}
	return out
}

func checkModulePaths(data workspaceData) []Finding {
	var out []Finding
	for _, m := range data.Modules {
		if m.ModulePath == "" {
			out = append(out, Finding{
				Code:     "MODULE_PATH_EMPTY",
				Severity: SeverityError,
				Message:  fmt.Sprintf("module path missing in %s", filepath.Join(m.Dir, "go.mod")),
				Context:  map[string]string{"dir": m.Dir},
			})
			continue
		}

		if err := module.CheckPath(m.ModulePath); err != nil {
			out = append(out, Finding{
				Code:     "MODULE_PATH_INVALID",
				Severity: SeverityError,
				Message:  fmt.Sprintf("invalid module path %q: %v", m.ModulePath, err),
				Context:  map[string]string{"dir": m.Dir, "modulePath": m.ModulePath},
			})
		}
	}
	return out
}

func checkGoVersionConsistency(data workspaceData) []Finding {
	var out []Finding

	workspaceVersion := normalizeGoVersion(data.WorkspaceGo)
	if data.WorkspaceGo == "" {
		out = append(out, Finding{
			Code:     "WORKSPACE_GO_VERSION_MISSING",
			Severity: SeverityWarning,
			Message:  "go.work has no go directive",
		})
	}

	versions := map[string]struct{}{}
	for _, m := range data.Modules {
		if m.GoVersion == "" {
			out = append(out, Finding{
				Code:     "MODULE_GO_VERSION_MISSING",
				Severity: SeverityWarning,
				Message:  fmt.Sprintf("module %s has no go directive", m.ModulePath),
				Context:  map[string]string{"module": m.ModulePath, "dir": m.Dir},
			})
			continue
		}

		normModule := normalizeGoVersion(m.GoVersion)
		versions[normModule] = struct{}{}

		if workspaceVersion != "" && compareGoVersion(normModule, workspaceVersion) > 0 {
			out = append(out, Finding{
				Code:     "MODULE_GO_HIGHER_THAN_WORKSPACE",
				Severity: SeverityWarning,
				Message:  fmt.Sprintf("module %s go=%s is higher than workspace go=%s", m.ModulePath, m.GoVersion, data.WorkspaceGo),
				Context: map[string]string{
					"module":      m.ModulePath,
					"moduleGo":    m.GoVersion,
					"workspaceGo": data.WorkspaceGo,
				},
			})
		}
	}

	if len(versions) > 1 {
		list := make([]string, 0, len(versions))
		for v := range versions {
			list = append(list, v)
		}
		sort.Strings(list)

		out = append(out, Finding{
			Code:     "MIXED_MODULE_GO_VERSIONS",
			Severity: SeverityWarning,
			Message:  "workspace modules use mixed go directives: " + strings.Join(list, ", "),
			Context:  map[string]string{"versions": strings.Join(list, ",")},
		})
	}

	return out
}

func checkReplaceRules(data workspaceData) []Finding {
	var out []Finding

	workspaceReplaces := map[string]Replace{}
	for _, r := range data.Replaces {
		key := replaceKey(r)
		if prev, exists := workspaceReplaces[key]; exists && !sameReplaceTarget(prev, r) {
			out = append(out, Finding{
				Code:     "WORKSPACE_REPLACE_CONFLICT",
				Severity: SeverityError,
				Message:  fmt.Sprintf("conflicting go.work replace for %s", key),
				Context: map[string]string{
					"old":       key,
					"firstNew":  renderReplaceTarget(prev),
					"secondNew": renderReplaceTarget(r),
				},
			})
		}
		workspaceReplaces[key] = r

		if f, ok := checkLocalReplacePath(r, data.Root); ok {
			out = append(out, f)
		}
	}

	moduleReplaceTargets := map[string]map[string][]string{}

	for _, m := range data.Modules {
		for _, r := range m.Replaces {
			key := replaceKey(r)
			target := renderReplaceTarget(r)

			if _, ok := moduleReplaceTargets[key]; !ok {
				moduleReplaceTargets[key] = map[string][]string{}
			}
			moduleReplaceTargets[key][target] = append(moduleReplaceTargets[key][target], m.ModulePath)

			if wr, exists := workspaceReplaces[key]; exists && !sameReplaceTarget(wr, r) {
				out = append(out, Finding{
					Code:     "MODULE_REPLACE_CONFLICTS_WITH_WORKSPACE",
					Severity: SeverityWarning,
					Message:  fmt.Sprintf("module replace conflicts with go.work replace for %s", key),
					Context: map[string]string{
						"module":          m.ModulePath,
						"moduleTarget":    target,
						"workspaceTarget": renderReplaceTarget(wr),
					},
				})
			}

			if f, ok := checkLocalReplacePath(r, m.Dir); ok {
				out = append(out, f)
			}
		}
	}

	for key, targets := range moduleReplaceTargets {
		if len(targets) <= 1 {
			continue
		}

		parts := make([]string, 0, len(targets))
		for target, mods := range targets {
			sort.Strings(mods)
			parts = append(parts, fmt.Sprintf("%s <- [%s]", target, strings.Join(mods, ",")))
		}
		sort.Strings(parts)

		out = append(out, Finding{
			Code:     "CROSS_MODULE_REPLACE_CONFLICT",
			Severity: SeverityWarning,
			Message:  fmt.Sprintf("modules define different replace targets for %s", key),
			Context:  map[string]string{"details": strings.Join(parts, "; ")},
		})
	}

	return out
}

func checkLocalReplacePath(r Replace, baseDir string) (Finding, bool) {
	if r.NewVersion != "" {
		return Finding{}, false
	}

	if !isLocalPath(r.NewPath) {
		return Finding{}, false
	}

	resolved := r.NewPath
	if !filepath.IsAbs(resolved) {
		resolved = filepath.Join(baseDir, resolved)
	}
	resolved = filepath.Clean(resolved)

	if _, err := os.Stat(resolved); err != nil {
		return Finding{
			Code:     "LOCAL_REPLACE_TARGET_MISSING",
			Severity: SeverityError,
			Message:  fmt.Sprintf("local replace target not found: %s", r.NewPath),
			Context: map[string]string{
				"old":          replaceKey(r),
				"new":          r.NewPath,
				"resolvedPath": resolved,
				"source":       r.Source,
			},
		}, true
	}

	return Finding{}, false
}

func isLocalPath(path string) bool {
	if path == "" {
		return false
	}
	if filepath.IsAbs(path) {
		return true
	}
	return path == "." || path == ".." || strings.HasPrefix(path, "./") || strings.HasPrefix(path, "../")
}

func replaceKey(r Replace) string {
	if r.OldVersion == "" {
		return r.OldPath
	}
	return r.OldPath + "@" + r.OldVersion
}

func renderReplaceTarget(r Replace) string {
	if r.NewVersion == "" {
		return r.NewPath
	}
	return r.NewPath + "@" + r.NewVersion
}

func sameReplaceTarget(a, b Replace) bool {
	return a.NewPath == b.NewPath && a.NewVersion == b.NewVersion
}

func normalizeGoVersion(v string) string {
	v = strings.TrimSpace(v)
	v = strings.TrimPrefix(v, "go")
	parts := strings.Split(v, ".")
	if len(parts) < 2 {
		return v
	}
	return parts[0] + "." + parts[1]
}

func compareGoVersion(a, b string) int {
	ma, na := parseGoVersion(a)
	mb, nb := parseGoVersion(b)
	if ma != mb {
		if ma < mb {
			return -1
		}
		return 1
	}
	if na < nb {
		return -1
	}
	if na > nb {
		return 1
	}
	return 0
}

func parseGoVersion(v string) (major int, minor int) {
	v = normalizeGoVersion(v)
	parts := strings.Split(v, ".")
	if len(parts) != 2 {
		return 0, 0
	}
	major, _ = strconv.Atoi(parts[0])
	minor, _ = strconv.Atoi(parts[1])
	return major, minor
}
