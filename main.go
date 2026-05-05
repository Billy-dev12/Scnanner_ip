package main

import (
	"fmt"
	"os"
	"os/exec"

	"Perangkat_go/app/controllers"
)

func main() {
	// Root Access Check: This tool requires raw socket access for scanning.
	// If the user is not running as root (EUID 0), the program will attempt 
	// to re-execute itself using 'sudo'.
	if os.Geteuid() != 0 {
		fmt.Println("🔐 Program ini membutuhkan akses ROOT untuk melakukan scanning jaringan.")
		fmt.Println("Meminta akses sudo...")
		
		// Get current executable path
		executable, err := os.Executable()
		if err != nil {
			// Fallback to os.Args[0] if executable path cannot be determined (e.g., during 'go run')
			executable = os.Args[0]
		}

		// Prepare the sudo command to re-run the same program with original arguments
		args := append([]string{executable}, os.Args[1:]...)
		cmd := exec.Command("sudo", args...)
		
		// Map standard streams to maintain interactivity
		cmd.Stdin = os.Stdin
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr

		err = cmd.Run()
		if err != nil {
			fmt.Printf("❌ Gagal mendapatkan akses root atau program dibatalkan: %v\n", err)
			os.Exit(1)
		}
		// Exit the current process after the sudo child process finishes
		return
	}

	// Initialize the scanner controller and start the interactive CLI loop
	scannerController := controllers.NewScannerController()
	scannerController.StartInteractive()
}


