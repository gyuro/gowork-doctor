package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"

	"github.com/gyuro/gowork-doctor/internal/doctor"
)

const version = "0.1.0"

func main() {
	var (
		root          string
		jsonOut       bool
		noProbe       bool
		failOnWarning bool
		showVersion   bool
	)

	flag.StringVar(&root, "root", ".", "path inside a Go workspace (go.work)")
	flag.BoolVar(&jsonOut, "json", false, "emit machine-readable JSON report")
	flag.BoolVar(&noProbe, "no-probe", false, "skip subprocess probes (go list / staged go work sync)")
	flag.BoolVar(&failOnWarning, "strict", false, "return non-zero on warnings (not only errors)")
	flag.BoolVar(&showVersion, "version", false, "print version")
	flag.Parse()

	if showVersion {
		fmt.Println(version)
		return
	}

	report, err := doctor.Diagnose(doctor.Options{
		RootPath:       root,
		RunProbes:      !noProbe,
		FailOnWarnings: failOnWarning,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	if jsonOut {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(report); err != nil {
			fmt.Fprintf(os.Stderr, "error: write json: %v\n", err)
			os.Exit(1)
		}
	} else {
		fmt.Print(doctor.RenderHuman(report))
	}

	os.Exit(doctor.ExitCode(report, failOnWarning))
}
