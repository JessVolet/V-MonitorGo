package installer

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRenderTemplates(t *testing.T) {
	binPath := "/opt/vmonitor/vmonitor-go"

	sd := string(renderSystemdService(binPath))
	if !strings.Contains(sd, "ExecStart="+binPath) {
		t.Fatalf("systemd template missing ExecStart: %s", sd)
	}
	if strings.Contains(sd, "{{BIN_PATH}}") {
		t.Fatal("systemd template still contains placeholder")
	}
	if strings.Contains(sd, "DynamicUser=yes") {
		t.Fatal("systemd template should not contain DynamicUser=yes")
	}

	orc := string(renderOpenRCScript(binPath))
	if !strings.Contains(orc, `command="`+binPath+`"`) {
		t.Fatalf("openrc template missing command: %s", orc)
	}

	ru := string(renderRunitScript(binPath))
	if !strings.Contains(ru, "exec "+binPath) {
		t.Fatalf("runit template missing exec: %s", ru)
	}
}

func TestDetectInitWith(t *testing.T) {
	makeLook := func(bins ...string) func(string) (string, error) {
		set := map[string]bool{}
		for _, b := range bins {
			set[b] = true
		}
		return func(name string) (string, error) {
			if set[name] {
				return "/bin/" + name, nil
			}
			return "", errors.New("not found")
		}
	}
	makeDirs := func(dirs ...string) func(string) bool {
		set := map[string]bool{}
		for _, d := range dirs {
			set[d] = true
		}
		return func(path string) bool {
			return set[path]
		}
	}

	if got := detectInitWith(makeLook("systemctl"), makeDirs("/run/systemd/system")); got != InitSystemd {
		t.Fatalf("expected systemd, got %s", got)
	}
	if got := detectInitWith(makeLook("systemctl"), makeDirs()); got != InitNone {
		t.Fatalf("expected none when /run/systemd/system missing, got %s", got)
	}
	if got := detectInitWith(makeLook("rc-service", "rc-update"), makeDirs()); got != InitOpenRC {
		t.Fatalf("expected openrc, got %s", got)
	}
	if got := detectInitWith(makeLook("sv"), makeDirs("/etc/sv")); got != InitRunit {
		t.Fatalf("expected runit, got %s", got)
	}
	if got := detectInitWith(makeLook(), makeDirs()); got != InitNone {
		t.Fatalf("expected none, got %s", got)
	}
}

func TestCopyPermissions(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "src")
	if err := os.WriteFile(src, []byte("hello"), 0600); err != nil {
		t.Fatal(err)
	}

	for _, mode := range []os.FileMode{0644, 0755} {
		dst := filepath.Join(dir, "dst-"+mode.String())
		if err := Copy(src, dst, mode); err != nil {
			t.Fatalf("Copy failed for mode %v: %v", mode, err)
		}
		info, err := os.Stat(dst)
		if err != nil {
			t.Fatal(err)
		}
		if info.Mode().Perm() != mode {
			t.Fatalf("expected mode %v, got %v", mode, info.Mode().Perm())
		}
	}
}

func TestUninstallLegacyGlances(t *testing.T) {
	dir := t.TempDir()
	legacyDir := filepath.Join(dir, "dotfiles-glances")
	legacyService := filepath.Join(dir, "glances-api.service")

	if err := os.MkdirAll(legacyDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(legacyService, []byte("[Unit]\n"), 0644); err != nil {
		t.Fatal(err)
	}

	var called [][]string
	mockRun := func(cmds [][]string) error {
		called = append(called, cmds...)
		return nil
	}

	if err := uninstallLegacyGlancesWith(InitSystemd, legacyDir, legacyService, mockRun); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if pathExists(legacyDir) {
		t.Fatal("expected legacy dir to be removed")
	}
	if pathExists(legacyService) {
		t.Fatal("expected legacy service file to be removed")
	}
	if len(called) != 2 {
		t.Fatalf("expected 2 systemctl calls (disable, daemon-reload), got %d: %v", len(called), called)
	}

	// Second call should be a no-op
	called = nil
	if err := uninstallLegacyGlancesWith(InitSystemd, legacyDir, legacyService, mockRun); err != nil {
		t.Fatalf("unexpected error on second call: %v", err)
	}
	if len(called) != 0 {
		t.Fatalf("expected no commands when legacy not present, got %v", called)
	}
}
