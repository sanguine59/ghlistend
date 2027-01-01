package cmd

import (
	"bytes"
	"strings"
	"testing"
)

func TestStartDebugLogging(t *testing.T) {
	flags := startCmd.Flags()
	flag := flags.Lookup("debug")
	if flag == nil || flag.DefValue != "false" {
		t.Fatal("start should have an opt-in --debug flag")
	}
	t.Cleanup(func() {
		_ = flags.Set("debug", flag.DefValue)
		flag.Changed = false
	})

	var output bytes.Buffer
	log := startLogger(&output)
	log.Debug("no changes")
	log.Info("ghlistend starting")
	if got := output.String(); strings.Contains(got, "no changes") || !strings.Contains(got, "ghlistend starting") {
		t.Fatalf("default logs = %q, want info only", got)
	}

	if err := flags.Parse([]string{"--debug"}); err != nil {
		t.Fatal(err)
	}
	output.Reset()
	startLogger(&output).Debug("no changes")
	if !strings.Contains(output.String(), "no changes") {
		t.Errorf("debug message missing with --debug: %q", output.String())
	}
}
