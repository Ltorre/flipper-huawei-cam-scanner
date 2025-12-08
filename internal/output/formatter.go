package output

import (
	"fmt"
	"strings"
	"time"

	"github.com/Ltorre/flipper-cam-scanner/internal/models"
	"github.com/Ltorre/flipper-cam-scanner/pkg/utils"
)

// PrintScanResult prints the scan results to console
func PrintScanResult(result *models.ScanResult, verbose bool) {
	printHeader()
	printScanConfig(result)
	printSummary(result)
	printCameras(result.Cameras, verbose)
}

func printHeader() {
	fmt.Println("╔════════════════════════════════════════════════════════════════╗")
	fmt.Println("║     MULTI-VENDOR CAMERA SCANNER - NETWORK RECONNAISSANCE      ║")
	fmt.Println("║              (Huawei & Xiaomi IP Cameras)                     ║")
	fmt.Println("╚════════════════════════════════════════════════════════════════╝")
	fmt.Println()
}

func printScanConfig(result *models.ScanResult) {
	fmt.Println("🔍 Scan Configuration")
	fmt.Printf("   ├─ Subnet: %s\n", result.Subnet)
	fmt.Printf("   ├─ Timestamp: %s\n", result.Timestamp.Format(time.RFC3339))
	fmt.Printf("   └─ Duration: %s\n", utils.FormatDuration(result.Duration))
	fmt.Println()
}

func printSummary(result *models.ScanResult) {
	fmt.Println("📊 Summary")
	fmt.Printf("   ├─ Total IPs scanned: %d\n", result.TotalIPs)
	fmt.Printf("   ├─ Cameras found: %d\n", result.CamerasFound)
	fmt.Printf("   │  ├─ Huawei: %d\n", result.HuaweiFound)
	fmt.Printf("   │  └─ Xiaomi: %d\n", result.XiaomiFound)
	fmt.Printf("   ├─ Accessible (no auth): %d\n", result.Accessible)
	fmt.Printf("   └─ Vulnerable: %d\n", result.Vulnerable)
	fmt.Println()
}

func printCameras(cameras []*models.Camera, verbose bool) {
	if len(cameras) == 0 {
		fmt.Println("❌ No cameras found")
		return
	}

	fmt.Println("🎥 Found Cameras")
	fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
	fmt.Println()

	for i, camera := range cameras {
		printCamera(i+1, camera, verbose)
		fmt.Println()
	}
}

func printCamera(num int, camera *models.Camera, verbose bool) {
	fmt.Printf("Camera #%d [%s]\n", num, camera.Vendor)
	fmt.Printf("   IP: %s\n", camera.IP)
	fmt.Printf("   Model: %s\n", camera.Model)
	fmt.Printf("   Firmware: %s\n", camera.Firmware)
	fmt.Printf("   Serial: %s\n", camera.SerialNumber)
	fmt.Printf("   Status: %s\n", formatStatus(camera.Status))

	if camera.RTSP.Accessible {
		fmt.Println()
		fmt.Println("   RTSP Access:")
		fmt.Printf("   ├─ Credentials: %s / %s\n", camera.RTSP.Username, maskPassword(camera.RTSP.Password))
		fmt.Printf("   ├─ Stream URL: %s\n", camera.RTSP.StreamURL)
		fmt.Printf("   ├─ Resolution: %s\n", camera.RTSP.Resolution)
		fmt.Printf("   ├─ Codec: %s\n", camera.RTSP.Codec)
	}

	if len(camera.Vulnerabilities) > 0 {
		fmt.Println()
		fmt.Printf("   Vulnerabilities: ⚠️  %d found\n", len(camera.Vulnerabilities))
		for _, vuln := range camera.Vulnerabilities {
			severity := formatSeverity(vuln.Severity)
			fmt.Printf("   ├─ %s: %s (%s)\n", vuln.CVE, vuln.Description, severity)
		}
	} else {
		fmt.Println()
		fmt.Println("   Vulnerabilities: ✅ None known")
	}

	if verbose {
		fmt.Println()
		fmt.Println("   HTTP Info:")
		fmt.Printf("   ├─ Port: %d\n", camera.HTTP.Port)
		fmt.Printf("   ├─ Auth Type: %s\n", camera.HTTP.AuthType)
		fmt.Printf("   ├─ Server: %s\n", camera.HTTP.ServerHeader)
		fmt.Printf("   └─ Response Time: %s\n", camera.HTTP.ResponseTime)
	}
}

func formatStatus(status string) string {
	switch status {
	case "accessible":
		return "✓ ACCESSIBLE"
	case "auth_required":
		return "⚠️ AUTH REQUIRED"
	case "offline":
		return "❌ OFFLINE"
	default:
		return "❓ UNKNOWN"
	}
}

func formatSeverity(severity string) string {
	switch severity {
	case "critical":
		return "CRITICAL"
	case "high":
		return "HIGH"
	case "medium":
		return "MEDIUM"
	case "low":
		return "LOW"
	default:
		return severity
	}
}

func maskPassword(password string) string {
	if len(password) == 0 {
		return "(empty)"
	}
	if len(password) <= 2 {
		return "****"
	}
	return password[:1] + "****"
}

// PrintProbeResult prints a single probe result
func PrintProbeResult(result models.ProbeResult) {
	if !result.IsCamera {
		fmt.Printf("❌ %s is not a recognized camera\n", result.IP)
		return
	}

	if result.Camera != nil {
		printHeader()
		printCamera(1, result.Camera, true)
	}
}

// PrintCompact prints a compact one-line summary for each camera
func PrintCompact(cameras []*models.Camera) {
	fmt.Printf("%-15s %-10s %-15s %-15s %-10s %s\n", "IP", "Vendor", "Model", "Firmware", "Status", "RTSP")
	fmt.Println(strings.Repeat("-", 90))

	for _, camera := range cameras {
		rtspStatus := "❌"
		if camera.RTSP.Accessible {
			rtspStatus = "✅"
		}
		fmt.Printf("%-15s %-10s %-15s %-15s %-10s %s\n",
			camera.IP,
			camera.Vendor,
			camera.Model,
			camera.Firmware,
			camera.Status,
			rtspStatus)
	}
}
