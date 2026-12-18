package installer

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"v-monitor/config"
)

//go:embed vmonitor-go.service
var ServiceTemplate []byte

type InitSystem string

const (
	InitSystemd InitSystem = "systemd"
	InitOpenRC  InitSystem = "openrc"
	InitRunit   InitSystem = "runit"
	InitNone    InitSystem = "none"
)

func dirExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

func detectInitWith(lookPath func(string) (string, error), existsDir func(string) bool) InitSystem {
	if _, err := lookPath("systemctl"); err == nil && existsDir("/run/systemd/system") {
		return InitSystemd
	}
	if _, err := lookPath("rc-service"); err == nil {
		if _, err := lookPath("rc-update"); err == nil {
			return InitOpenRC
		}
	}
	if _, err := lookPath("sv"); err == nil && existsDir("/etc/sv") {
		return InitRunit
	}
	return InitNone
}

func DetectInit() InitSystem {
	return detectInitWith(exec.LookPath, dirExists)
}

func findConfigSource(exePath string) (string, bool) {
	candidates := []string{
		"config.json",
		filepath.Join(filepath.Dir(exePath), "config.json"),
	}
	for _, candidate := range candidates {
		if info, err := os.Stat(candidate); err == nil && !info.IsDir() {
			return candidate, true
		}
	}
	return "", false
}

func runCommands(commands [][]string) error {
	for _, cmdArgs := range commands {
		cmd := exec.Command(cmdArgs[0], cmdArgs[1:]...)
		if out, err := cmd.CombinedOutput(); err != nil {
			return fmt.Errorf("error exec %v: %v (%s)", cmdArgs, err, string(out))
		}
	}
	return nil
}

func installSystemd(cfg config.Config) error {
	servicePath := cfg.ServiceRute
	if servicePath == "" {
		servicePath = "/etc/systemd/system/vmonitor-go.service"
	}

	if err := os.WriteFile(servicePath, renderSystemdService(cfg.BinRute), 0644); err != nil {
		return fmt.Errorf("failed to write %s: %w", servicePath, err)
	}
	fmt.Println("systemd service created at", servicePath)

	commands := [][]string{
		{"systemctl", "daemon-reload"},
		{"systemctl", "enable", "--now", "vmonitor-go.service"},
		{"systemctl", "restart", "vmonitor-go.service"},
	}
	if err := runCommands(commands); err != nil {
		return err
	}
	fmt.Println("systemd service enabled and started")
	return nil
}

func installOpenRC(cfg config.Config) error {
	servicePath := "/etc/init.d/vmonitor-go"
	if err := os.WriteFile(servicePath, renderOpenRCScript(cfg.BinRute), 0755); err != nil {
		return fmt.Errorf("failed to write %s: %w", servicePath, err)
	}
	fmt.Println("OpenRC service created at", servicePath)

	commands := [][]string{
		{"rc-update", "add", "vmonitor-go", "default"},
		{"rc-service", "vmonitor-go", "restart"},
	}
	if err := runCommands(commands); err != nil {
		return err
	}
	fmt.Println("OpenRC service enabled and started")
	return nil
}

func installRunit(cfg config.Config) error {
	serviceDir := "/etc/sv/vmonitor-go"
	if err := os.MkdirAll(serviceDir, 0755); err != nil {
		return fmt.Errorf("failed to create %s: %w", serviceDir, err)
	}

	runPath := filepath.Join(serviceDir, "run")
	if err := os.WriteFile(runPath, renderRunitScript(cfg.BinRute), 0755); err != nil {
		return fmt.Errorf("failed to write %s: %w", runPath, err)
	}

	linkPath := "/var/service/vmonitor-go"
	if _, err := os.Lstat(linkPath); os.IsNotExist(err) {
		if err := os.Symlink(serviceDir, linkPath); err != nil {
			return fmt.Errorf("failed to symlink %s -> %s: %w", linkPath, serviceDir, err)
		}
	}
	fmt.Println("runit service enabled at", linkPath)
	return nil
}

const (
	legacyGlancesDir     = "/opt/dotfiles-glances"
	legacyGlancesService = "/etc/systemd/system/glances-api.service"
)

func pathExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func uninstallLegacyGlancesWith(initSys InitSystem, dirPath, servicePath string, runCmd func([][]string) error) error {
	hasDir := pathExists(dirPath)
	hasService := pathExists(servicePath)
	if !hasDir && !hasService {
		return nil
	}

	fmt.Println("Legacy dotfiles-glances detected, uninstalling...")

	if hasService {
		if initSys == InitSystemd {
			_ = runCmd([][]string{
				{"systemctl", "disable", "--now", "glances-api.service"},
			})
		}
		if err := os.Remove(servicePath); err != nil && !os.IsNotExist(err) {
			return fmt.Errorf("failed to remove %s: %w", servicePath, err)
		}
		if initSys == InitSystemd {
			_ = runCmd([][]string{
				{"systemctl", "daemon-reload"},
			})
		}
		fmt.Println("Removed legacy service", servicePath)
	}

	if hasDir {
		if err := os.RemoveAll(dirPath); err != nil {
			return fmt.Errorf("failed to remove %s: %w", dirPath, err)
		}
		fmt.Println("Removed legacy directory", dirPath)
	}

	fmt.Println("Legacy dotfiles-glances removed")
	return nil
}

func UninstallLegacy() error {
	return uninstallLegacyGlancesWith(DetectInit(), legacyGlancesDir, legacyGlancesService, runCommands)
}

func Uninstall(cfg config.Config) error {
	if os.Geteuid() != 0 {
		return fmt.Errorf("you need sudo for this")
	}

	initSys := DetectInit()
	switch initSys {
	case InitSystemd:
		servicePath := cfg.ServiceRute
		if servicePath == "" {
			servicePath = "/etc/systemd/system/vmonitor-go.service"
		}
		_ = runCommands([][]string{
			{"systemctl", "disable", "--now", "vmonitor-go.service"},
		})
		if err := os.Remove(servicePath); err != nil && !os.IsNotExist(err) {
			return fmt.Errorf("failed to remove %s: %w", servicePath, err)
		}
		_ = runCommands([][]string{
			{"systemctl", "daemon-reload"},
		})
		fmt.Println("Removed systemd service", servicePath)
	case InitOpenRC:
		_ = runCommands([][]string{
			{"rc-service", "vmonitor-go", "stop"},
			{"rc-update", "del", "vmonitor-go", "default"},
		})
		if err := os.Remove("/etc/init.d/vmonitor-go"); err != nil && !os.IsNotExist(err) {
			return fmt.Errorf("failed to remove /etc/init.d/vmonitor-go: %w", err)
		}
		fmt.Println("Removed OpenRC service /etc/init.d/vmonitor-go")
	case InitRunit:
		if err := os.Remove("/var/service/vmonitor-go"); err != nil && !os.IsNotExist(err) {
			return fmt.Errorf("failed to remove /var/service/vmonitor-go: %w", err)
		}
		if err := os.RemoveAll("/etc/sv/vmonitor-go"); err != nil {
			return fmt.Errorf("failed to remove /etc/sv/vmonitor-go: %w", err)
		}
		fmt.Println("Removed runit service /etc/sv/vmonitor-go")
	}

	if cfg.BinRute != "" {
		if err := os.Remove(cfg.BinRute); err != nil && !os.IsNotExist(err) {
			return fmt.Errorf("failed to remove %s: %w", cfg.BinRute, err)
		}
		fmt.Println("Removed binary", cfg.BinRute)
	}

	if err := os.RemoveAll("/etc/vmonitor-go"); err != nil {
		return fmt.Errorf("failed to remove /etc/vmonitor-go: %w", err)
	}
	fmt.Println("Removed config directory /etc/vmonitor-go")
	fmt.Println("V-MonitorGo uninstalled")
	return nil
}

func Install(cfg config.Config) error {
	if os.Geteuid() != 0 {
		return fmt.Errorf("you need sudo for this")
	}

	if err := UninstallLegacy(); err != nil {
		return fmt.Errorf("failed to remove legacy dotfiles-glances: %w", err)
	}

	exePath, err := os.Executable()
	if err != nil {
		return fmt.Errorf("can't locate current binary: %w", err)
	}

	if err := Copy(exePath, cfg.BinRute, 0755); err != nil {
		return fmt.Errorf("failed to copy binary: %w", err)
	}
	fmt.Println("Binary copied to", cfg.BinRute)

	configDir := "/etc/vmonitor-go"
	if err := os.MkdirAll(configDir, 0755); err != nil {
		return fmt.Errorf("failed to create config directory: %w", err)
	}

	configDest := filepath.Join(configDir, "config.json")
	if src, ok := findConfigSource(exePath); ok {
		if err := Copy(src, configDest, 0644); err != nil {
			return fmt.Errorf("failed to copy %s to %s: %w", src, configDest, err)
		}
		fmt.Println("Config copied to", configDest)
	} else if _, err := os.Stat(configDest); err != nil {
		return fmt.Errorf("config.json not found near current directory or executable, and %s does not exist", configDest)
	} else {
		fmt.Println("Keeping existing config at", configDest)
	}

	if err := SaveConfig(configDest, cfg); err != nil {
		return fmt.Errorf("failed to save config to %s: %w", configDest, err)
	}
	fmt.Println("Configured HTTP port:", cfg.HTTPPort)

	initSys := DetectInit()
	fmt.Println("Detected init system:", initSys)

	switch initSys {
	case InitSystemd:
		return installSystemd(cfg)
	case InitOpenRC:
		return installOpenRC(cfg)
	case InitRunit:
		return installRunit(cfg)
	default:
		fmt.Printf("No supported init system detected (systemd, openrc, runit).\nBinary and config are installed. Run manually with:\n  %s\n", cfg.BinRute)
		return nil
	}
}

func SaveConfig(dst string, cfg config.Config) error {
	data, err := json.MarshalIndent(cfg, "", "\t")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	return os.WriteFile(dst, data, 0644)
}

func Copy(src, dst string, mode os.FileMode) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	// Write to a temporary file in the same directory and rename atomically
	// to avoid "text file busy" when replacing a running binary.
	tmpFile, err := os.CreateTemp(filepath.Dir(dst), "."+filepath.Base(dst)+".tmp-*")
	if err != nil {
		return err
	}
	tmpPath := tmpFile.Name()

	if _, err := io.Copy(tmpFile, in); err != nil {
		tmpFile.Close()
		_ = os.Remove(tmpPath)
		return err
	}
	if err := tmpFile.Chmod(mode); err != nil {
		tmpFile.Close()
		_ = os.Remove(tmpPath)
		return err
	}
	if err := tmpFile.Close(); err != nil {
		_ = os.Remove(tmpPath)
		return err
	}

	if err := os.Rename(tmpPath, dst); err != nil {
		_ = os.Remove(tmpPath)
		return err
	}
	return nil
}
