package output

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/Ltorre/flipper-cam-scanner/internal/models"
)

// ExportResults exports scan results to a file in the specified format
func ExportResults(result *models.ScanResult, format string, filename string) error {
	switch format {
	case "json":
		return exportJSON(result, filename)
	case "csv":
		return exportCSV(result, filename)
	default:
		return fmt.Errorf("unsupported format: %s", format)
	}
}

func exportJSON(result *models.ScanResult, filename string) error {
	data, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal JSON: %w", err)
	}

	err = os.WriteFile(filename, data, 0644)
	if err != nil {
		return fmt.Errorf("failed to write file: %w", err)
	}

	return nil
}

func exportCSV(result *models.ScanResult, filename string) error {
	file, err := os.Create(filename)
	if err != nil {
		return fmt.Errorf("failed to create file: %w", err)
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	// Write header
	header := []string{
		"IP", "Vendor", "Model", "Firmware", "Serial", "Status",
		"RTSP_Accessible", "RTSP_Username", "RTSP_StreamURL",
		"HTTP_Port", "HTTP_AuthType", "Vulnerabilities",
	}
	if err := writer.Write(header); err != nil {
		return fmt.Errorf("failed to write header: %w", err)
	}

	// Write camera data
	for _, camera := range result.Cameras {
		rtspAccessible := "No"
		if camera.RTSP.Accessible {
			rtspAccessible = "Yes"
		}

		vulnCount := fmt.Sprintf("%d", len(camera.Vulnerabilities))

		row := []string{
			camera.IP,
			camera.Vendor,
			camera.Model,
			camera.Firmware,
			camera.SerialNumber,
			camera.Status,
			rtspAccessible,
			camera.RTSP.Username,
			camera.RTSP.StreamURL,
			fmt.Sprintf("%d", camera.HTTP.Port),
			camera.HTTP.AuthType,
			vulnCount,
		}

		if err := writer.Write(row); err != nil {
			return fmt.Errorf("failed to write row: %w", err)
		}
	}

	return nil
}

// ExportCamera exports a single camera to JSON
func ExportCamera(camera *models.Camera, filename string) error {
	data, err := json.MarshalIndent(camera, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal JSON: %w", err)
	}

	err = os.WriteFile(filename, data, 0644)
	if err != nil {
		return fmt.Errorf("failed to write file: %w", err)
	}

	return nil
}

// ExportMarkdown exports results as a markdown report
func ExportMarkdown(result *models.ScanResult, filename string) error {
	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	fmt.Fprintf(file, "# Multi-Vendor Camera Security Scan Report\n\n")
	fmt.Fprintf(file, "**Scan Date:** %s\n\n", time.Now().Format(time.RFC3339))
	fmt.Fprintf(file, "**Subnet:** %s\n\n", result.Subnet)
	fmt.Fprintf(file, "**Duration:** %s\n\n", result.Duration)

	fmt.Fprintf(file, "## Summary\n\n")
	fmt.Fprintf(file, "- Total IPs Scanned: %d\n", result.TotalIPs)
	fmt.Fprintf(file, "- Cameras Found: %d\n", result.CamerasFound)
	fmt.Fprintf(file, "  - Huawei: %d\n", result.HuaweiFound)
	fmt.Fprintf(file, "  - Xiaomi: %d\n", result.XiaomiFound)
	fmt.Fprintf(file, "- Accessible: %d\n", result.Accessible)
	fmt.Fprintf(file, "- Vulnerable: %d\n\n", result.Vulnerable)

	fmt.Fprintf(file, "## Discovered Cameras\n\n")

	for i, camera := range result.Cameras {
		fmt.Fprintf(file, "### Camera #%d: %s [%s]\n\n", i+1, camera.IP, camera.Vendor)
		fmt.Fprintf(file, "- **Model:** %s\n", camera.Model)
		fmt.Fprintf(file, "- **Firmware:** %s\n", camera.Firmware)
		fmt.Fprintf(file, "- **Status:** %s\n", camera.Status)

		if camera.RTSP.Accessible {
			fmt.Fprintf(file, "- **RTSP URL:** `%s`\n", camera.RTSP.StreamURL)
		}

		if len(camera.Vulnerabilities) > 0 {
			fmt.Fprintf(file, "\n**Vulnerabilities:**\n\n")
			for _, vuln := range camera.Vulnerabilities {
				fmt.Fprintf(file, "- **%s** (%s): %s\n", vuln.CVE, vuln.Severity, vuln.Description)
			}
		}

		fmt.Fprintf(file, "\n")
	}

	return nil
}
