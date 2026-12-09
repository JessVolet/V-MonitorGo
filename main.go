package main

import (
	"fmt"
	"os"
	"os/signal"
	"time"
	"syscall"
	
	"v-monitor/config"
	"v-monitor/installer"
	"v-monitor/core"
)

func main() {

	cfg, err := config.Charge("/etc/vmonitor-go/config.json")
	if err != nil {
		cfg, err = config.Charge("config.json")
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error on charge the configuration")
			os.Exit(1)	
		}
	}

	// Installer
	if len(os.Args) > 1 && os.Args[1] == "install" {
		if err := installer.Install(cfg); err != nil {
			fmt.Fprintf(os.Stderr, "Install error: %v\n", err)
			os.Exit(1)
		}
		return
	}


	// Main Function
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	interval := time.Duration(cfg.IntervalS) * time.Second

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	fmt.Println("Agent start")
	for {
		select {
		case <-ticker.C:

			//Uptime
			uptime, err := core.Uptime()
			if err != nil {
				fmt.Printf("Failed to read: %v\n", err)
			}else{
				fmt.Printf("Hours: %d | Minuts: %d\n", uptime[0], uptime[1])
			}

			//RamMemory

			memory, err := core.MemoryRead("GB")
			var memoryAlert bool;
			if err != nil { fmt.Printf("Failed to read: %v\n", err)
			}else { 
				memoryMin := 100 - (cfg.Umbrals.RAMMax)
				if memory.MemAvailible < memoryMin{ memoryAlert = true }else{ memoryAlert = false }
				
				fmt.Printf("RAM: %.2f / %.2f GB | Swap: %.2f / %.2f GB | MemAvalible: %.2f%% (Alert %v)\n", 
				memory.MemFree, memory.MemTotal, memory.SwapFree, memory.SwapTotal, memory.MemAvailible, memoryAlert)
			}

		case sig := <-sigChan:
			fmt.Printf("Stopping the agent... \n", sig)
			return
		}
	}
}
