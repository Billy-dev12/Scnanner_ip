package controllers

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"

	"Perangkat_go/app/models"
)

type ScannerController struct{}

func NewScannerController() *ScannerController {
	return &ScannerController{}
}

// ScanNetwork runs bettercap to discover devices on the local network.
// It requires bettercap to be installed and accessible in the system PATH.
func (c *ScannerController) ScanNetwork() []models.Device {
	fmt.Println("\n==================================================")
	fmt.Println("🔍 Memulai Scan Jaringan dengan Bettercap...")
	fmt.Println("==================================================")

	// Command explanation:
	// -no-colors: disable color output for easier parsing
	// -eval: run sequence of commands: 
	//   1. net.probe on: start active discovery
	//   2. sleep 5: wait for responses
	//   3. net.show: display the results table
	//   4. quit: exit bettercap
	cmd := exec.Command("bettercap", "-no-colors", "-eval", "net.probe on; sleep 5; net.show; quit")
	output, err := cmd.CombinedOutput()

	if err != nil {
		fmt.Printf("❌ Error saat menjalankan bettercap: %s\n", err)
		fmt.Println("Pastikan bettercap sudah terinstall dan program ini dijalankan dengan 'sudo'.")
		return nil
	}

	return c.ParseAndPrint(string(output))
}

// ParseAndPrint extracts device information from the bettercap output using regex.
func (c *ScannerController) ParseAndPrint(output string) []models.Device {
	lines := strings.Split(output, "\n")
	var devices []models.Device

	// Regex for detecting Bettercap table rows (supports both | and │ delimiters)
	// Captures: IP, MAC, Name, Vendor
	rowRegex := regexp.MustCompile(`[|│]\s*([0-9.]+)\s*[|│]\s*([0-9a-fA-F:]+)\s*[|│]\s*([^|│]*)[|│]\s*([^|│]*)[|│]`)

	for _, line := range lines {
		matches := rowRegex.FindStringSubmatch(line)
		if len(matches) >= 5 {
			ip := strings.TrimSpace(matches[1])
			mac := strings.TrimSpace(matches[2])
			name := strings.TrimSpace(matches[3])
			vendor := strings.TrimSpace(matches[4])

			// Skip header row
			if ip == "IP" || ip == "" {
				continue
			}

			if name == "" {
				name = "Tidak Diketahui"
			}

			devices = append(devices, models.Device{
				IP:     ip,
				MAC:    mac,
				Name:   name,
				Vendor: vendor,
			})
		}
	}

	if len(devices) == 0 {
		fmt.Println("⚠️ Tidak ada perangkat yang ditemukan atau output tidak sesuai.")
		return nil
	}

	// Print formatted list of discovered devices
	fmt.Printf("\n🎉 Ditemukan %d Perangkat:\n\n", len(devices))
	for i, dev := range devices {
		fmt.Printf("[%d] 📱 %s\n", i+1, dev.Name)
		fmt.Printf("    🌐 IP     : %s\n", dev.IP)
		fmt.Printf("    🔒 MAC    : %s\n", dev.MAC)
		fmt.Printf("    🏭 Vendor : %s\n", dev.Vendor)
		fmt.Println("    ----------------------------------------------")
	}

	return devices
}

// DeepScan performs a detailed audit of a specific IP address using Nmap.
// It saves the raw XML output to output.xml.
func (c *ScannerController) DeepScan(ip string) {
	fmt.Printf("\n🚀 Memulai Deep Scan menggunakan Nmap untuk IP: %s...\n", ip)
	fmt.Println("⏳ Ini akan memakan waktu 1-2 menit. Harap bersabar...")

	// Command explanation:
	// -A: OS detection, version detection, script scanning, and traceroute
	// -Pn: Treat all hosts as online (skip discovery)
	// -oX: Save output in XML format
	cmd := exec.Command("nmap", "-A", "-Pn", "-oX", "output.xml", ip)
	output, err := cmd.CombinedOutput()

	if err != nil {
		fmt.Printf("❌ Error saat menjalankan Nmap: %s\n", err)
		return
	}

	fmt.Println("\n================== HASIL DEEP SCAN NMAP ==================")
	fmt.Println(string(output))
	fmt.Println("==========================================================")
}

// StartInteractive provides a CLI menu loop for the user.
func (c *ScannerController) StartInteractive() {
	for {
		devices := c.ScanNetwork()
		if len(devices) == 0 {
			fmt.Println("Gagal memuat daftar perangkat.")
			break
		}

		reader := bufio.NewReader(os.Stdin)
		fmt.Print("\n👉 Pilih nomor perangkat untuk scan mendalam (atau 'q' untuk keluar): ")
		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(input)

		if input == "q" || input == "Q" {
			fmt.Println("Keluar dari program. Terima kasih!")
			break
		}

		choice, err := strconv.Atoi(input)
		if err != nil || choice < 1 || choice > len(devices) {
			fmt.Println("❌ Input tidak valid. Silakan pilih nomor yang tertera.")
			continue
		}

		targetIP := devices[choice-1].IP
		c.DeepScan(targetIP)

		fmt.Print("\nTekan ENTER untuk kembali ke daftar perangkat...")
		reader.ReadString('\n')
	}
}

