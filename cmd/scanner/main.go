package main

import (
	"fmt"
	"os"
	"time"

	"github.com/Ltorre/flipper-cam-scanner/internal/config"
	"github.com/Ltorre/flipper-cam-scanner/internal/discovery"
	"github.com/Ltorre/flipper-cam-scanner/internal/http"
	"github.com/Ltorre/flipper-cam-scanner/internal/models"
	"github.com/Ltorre/flipper-cam-scanner/internal/output"
	"github.com/Ltorre/flipper-cam-scanner/internal/rtsp"
	"github.com/Ltorre/flipper-cam-scanner/pkg/logger"
	"github.com/spf13/cobra"
)

var (
	verbose        bool
	timeout        time.Duration
	threads        int
	outputFormat   string
	outputFile     string
	skipDefaults   bool
	fullScan       bool
	exportMarkdown bool
)

func main() {
	rootCmd := &cobra.Command{
		Use:   "huawei-scanner",
		Short: "Multi-Vendor Camera Scanner (Huawei & Xiaomi)",
		Long: `A comprehensive tool for discovering, fingerprinting, and testing
Huawei and Xiaomi IP cameras on a local network.

⚠️  USE ONLY ON NETWORKS YOU OWN OR HAVE PERMISSION TO TEST`,
	}

	scanCmd := &cobra.Command{
		Use:   "scan --subnet CIDR",
		Short: "Scan a network subnet for Huawei and Xiaomi cameras",
		Run:   runScan,
	}

	probeCmd := &cobra.Command{
		Use:   "probe --ip IP",
		Short: "Probe a specific IP for camera identification",
		Run:   runProbe,
	}

	rtspCmd := &cobra.Command{
		Use:   "rtsp --ip IP",
		Short: "Test RTSP access on a camera",
		Run:   runRTSP,
	}

	// Global flags
	rootCmd.PersistentFlags().BoolVarP(&verbose, "verbose", "v", false, "Verbose output")
	rootCmd.PersistentFlags().DurationVar(&timeout, "timeout", config.DefaultTimeout, "Connection timeout")
	rootCmd.PersistentFlags().IntVar(&threads, "threads", config.MaxConcurrency, "Max concurrent operations")
	rootCmd.PersistentFlags().StringVar(&outputFormat, "format", "json", "Output format (json/csv)")
	rootCmd.PersistentFlags().StringVarP(&outputFile, "output", "o", "", "Output file")

	// Scan command flags
	var subnet string
	scanCmd.Flags().StringVar(&subnet, "subnet", "", "Target subnet in CIDR notation (required)")
	scanCmd.Flags().BoolVar(&skipDefaults, "skip-defaults", false, "Skip testing default credentials")
	scanCmd.Flags().BoolVar(&exportMarkdown, "markdown", false, "Also export markdown report")
	scanCmd.MarkFlagRequired("subnet")

	// Probe command flags
	var probeIP string
	probeCmd.Flags().StringVar(&probeIP, "ip", "", "Target IP address (required)")
	probeCmd.Flags().BoolVar(&fullScan, "full", false, "Run full vulnerability scan")
	probeCmd.MarkFlagRequired("ip")

	// RTSP command flags
	var (
		rtspIP     string
		rtspUser   string
		rtspPass   string
		rtspStream string
	)
	rtspCmd.Flags().StringVar(&rtspIP, "ip", "", "Target IP address (required)")
	rtspCmd.Flags().StringVar(&rtspUser, "user", "", "Username")
	rtspCmd.Flags().StringVar(&rtspPass, "pass", "", "Password")
	rtspCmd.Flags().StringVar(&rtspStream, "stream", "", "Custom stream path")
	rtspCmd.MarkFlagRequired("ip")

	rootCmd.AddCommand(scanCmd, probeCmd, rtspCmd)

	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

func runScan(cmd *cobra.Command, args []string) {
	logger.SetVerbose(verbose)
	subnet, _ := cmd.Flags().GetString("subnet")

	logger.Infof("Starting network scan on %s", subnet)

	options := models.ScanOptions{
		Subnet:         subnet,
		Timeout:        timeout,
		MaxConcurrency: threads,
		Ports:          config.CommonPorts,
		SkipDefaults:   skipDefaults,
		Verbose:        verbose,
	}

	result, err := discovery.ScanSubnet(options)
	if err != nil {
		logger.Fatalf("Scan failed: %v", err)
	}

	// Test RTSP credentials for accessible cameras
	if !skipDefaults {
		testRTSPAccess(result.Cameras)
	}

	// Check vulnerabilities
	for _, camera := range result.Cameras {
		camera.Vulnerabilities = http.CheckVulnerabilities(camera)
		if len(camera.Vulnerabilities) > 0 {
			result.Vulnerable++
		}
	}

	// Print results
	output.PrintScanResult(result, verbose)

	// Export if requested
	if outputFile != "" {
		if err := output.ExportResults(result, outputFormat, outputFile); err != nil {
			logger.Errorf("Failed to export results: %v", err)
		} else {
			logger.Infof("Results exported to %s", outputFile)
		}

		if exportMarkdown {
			mdFile := outputFile + ".md"
			if err := output.ExportMarkdown(result, mdFile); err != nil {
				logger.Errorf("Failed to export markdown: %v", err)
			} else {
				logger.Infof("Markdown report exported to %s", mdFile)
			}
		}
	}
}

func runProbe(cmd *cobra.Command, args []string) {
	logger.SetVerbose(verbose)
	ip, _ := cmd.Flags().GetString("ip")

	logger.Infof("Probing %s for camera identification", ip)

	result := discovery.ProbeIP(ip, config.CommonPorts, timeout)

	if result.Error != nil {
		logger.Errorf("Probe error: %v", result.Error)
	}

	if !result.IsCamera {
		fmt.Printf("❌ %s is not a recognized camera (Huawei/Xiaomi)\n", ip)
		return
	}

	// Test RTSP if camera found
	if result.Camera != nil && !skipDefaults {
		testRTSPForCamera(result.Camera)
		result.Camera.Vulnerabilities = http.CheckVulnerabilities(result.Camera)
	}

	output.PrintProbeResult(result)

	// Export single camera if requested
	if outputFile != "" && result.Camera != nil {
		if err := output.ExportCamera(result.Camera, outputFile); err != nil {
			logger.Errorf("Failed to export: %v", err)
		} else {
			logger.Infof("Camera data exported to %s", outputFile)
		}
	}
}

func runRTSP(cmd *cobra.Command, args []string) {
	logger.SetVerbose(verbose)
	ip, _ := cmd.Flags().GetString("ip")
	user, _ := cmd.Flags().GetString("user")
	pass, _ := cmd.Flags().GetString("pass")

	logger.Infof("Testing RTSP access on %s", ip)

	accessible, streamInfo, err := rtsp.TestRTSPStream(ip, config.DefaultRTSPPort, user, pass, timeout)
	if err != nil {
		logger.Errorf("RTSP test failed: %v", err)
		return
	}

	if accessible {
		fmt.Println("✅ RTSP stream accessible!")
		fmt.Printf("Stream URL: %s\n", streamInfo.StreamURL)
		fmt.Printf("Codec: %s\n", streamInfo.VideoCodec)
		fmt.Printf("Resolution: %s\n", streamInfo.Resolution)
	} else {
		fmt.Println("❌ RTSP stream not accessible")
	}
}

func testRTSPAccess(cameras []*models.Camera) {
	logger.Info("Testing RTSP access with default credentials...")

	for _, camera := range cameras {
		testRTSPForCamera(camera)
	}
}

func testRTSPForCamera(camera *models.Camera) {
	// Get vendor-aware credentials
	creds := rtsp.GetCredentialsByVendorAndModel(camera.Vendor, camera.Model)

	// Add serial/MAC based credentials
	if camera.SerialNumber != "" && camera.SerialNumber != "Unknown" {
		creds = append(creds, rtsp.GenerateCredentialsFromSerial(camera.SerialNumber)...)
	}

	accessible, validCred, streamInfo, err := rtsp.TestCredentials(
		camera.IP,
		config.DefaultRTSPPort,
		creds,
		timeout,
	)

	if err == nil && accessible {
		camera.RTSP.Accessible = true
		camera.RTSP.Username = validCred.Username
		camera.RTSP.Password = validCred.Password
		camera.RTSP.StreamURL = streamInfo.StreamURL
		camera.RTSP.Resolution = streamInfo.Resolution
		camera.RTSP.Codec = streamInfo.VideoCodec
		camera.Status = "accessible"
	}
}
