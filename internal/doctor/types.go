package doctor

import "time"

type Severity string

const (
	SeverityInfo    Severity = "info"
	SeverityWarning Severity = "warning"
	SeverityError   Severity = "error"
)

type Finding struct {
	Code     string            `json:"code"`
	Severity Severity          `json:"severity"`
	Message  string            `json:"message"`
	Context  map[string]string `json:"context,omitempty"`
}

type Replace struct {
	OldPath    string `json:"oldPath"`
	OldVersion string `json:"oldVersion,omitempty"`
	NewPath    string `json:"newPath"`
	NewVersion string `json:"newVersion,omitempty"`
	Source     string `json:"source"`
}

type ModuleInfo struct {
	Dir        string    `json:"dir"`
	ModulePath string    `json:"modulePath,omitempty"`
	GoVersion  string    `json:"goVersion,omitempty"`
	Replaces   []Replace `json:"replaces,omitempty"`
}

type ProbeResult struct {
	Command        string `json:"command"`
	ExitCode       int    `json:"exitCode"`
	Status         string `json:"status"`
	Classification string `json:"classification,omitempty"`
	Stdout         string `json:"stdout,omitempty"`
	Stderr         string `json:"stderr,omitempty"`
}

type Report struct {
	WorkspaceRoot string        `json:"workspaceRoot"`
	WorkspaceGo   string        `json:"workspaceGo,omitempty"`
	GeneratedAt   time.Time     `json:"generatedAt"`
	Modules       []ModuleInfo  `json:"modules"`
	Findings      []Finding     `json:"findings"`
	Probes        []ProbeResult `json:"probes,omitempty"`
}

type Options struct {
	RootPath       string
	RunProbes      bool
	FailOnWarnings bool
}
