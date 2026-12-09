package installer

import (
	_ "embed"
	"fmt"
	"io"
	"os"
	"os/exec"
	"v-monitor/config"
)

//go:embed vmonitor-go.service
var ServiceTemplate []byte


func Install(cfg config.Config) error {
	if os.Geteuid() != 0 {
		return fmt.Errorf("You need sudo for this")
	}

	ActualRute, err := os.Executable()
	if err != nil {
		return fmt.Errorf("Can't locate the actual bin: %w", err)
	}

	if err := Copy(ActualRute, cfg.BinRute); err != nil {
		return fmt.Errorf("Failed to copy the bin: %w", err)
	}
	fmt.Println("Bin copied to", cfg.BinRute)


	if err := os.MkdirAll("/etc/vmonitor-go", 0755); err != nil{
		return fmt.Errorf("Failed to create config directory")
	}
	fmt.Println("Config directory created successfuly")

	if err := Copy("config.json", "/etc/vmonitor-go/config.json"); err != nil {
		return fmt.Errorf("Failed to copy config.json on '/etc/vmonitor-go/")
	}

	// Crear el archivo .service y uso ServiceTemplate
	if err := os.WriteFile(cfg.ServiceRute, ServiceTemplate, 0644); err != nil {
		return fmt.Errorf("Failed to write %s on: %w", cfg.ServiceRute, err)
	}
	fmt.Println("Successful service created on: ", cfg.ServiceRute)

	comandos := [][]string {
		{"systemctl", "daemon-reload"},
		{"systemctl", "enable", "--now", "vmonitor-go.service"},
	}

	for _, cmdArgs := range comandos {
		cmd := exec.Command(cmdArgs[0], cmdArgs[1:]...)
		if salida, err := cmd.CombinedOutput(); err != nil {
			return fmt.Errorf("error exec %v: %v (%s)", cmdArgs, err, string(salida))
		}
	}

	fmt.Println("Service started and enabled")
	return nil
}


func Copy(origen, destino string) error {
	in, err := os.Open(origen)
	if err != nil {
		return err
	}
	defer in.Close()

	// 0755 otorga permisos de ejecucion
	out, err := os.OpenFile(destino, os.O_CREATE|os.O_WRONLY|os.O_TRUNC,0755)
	if err != nil {
		return err
	}
	defer out.Close()

	_, err = io.Copy(out, in)
	return err
}