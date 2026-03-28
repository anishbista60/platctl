package main

import "testing"

func TestUninstallCmdHasConfigAndAllFlags(t *testing.T) {
	cmd := newUninstallCmd(&rootOptions{})

	if cmd.Flags().Lookup("config") == nil {
		t.Fatalf("expected uninstall command to have --config flag")
	}
	if cmd.Flags().Lookup("all") == nil {
		t.Fatalf("expected uninstall command to have --all flag")
	}
}
