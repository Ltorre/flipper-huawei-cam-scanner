package discovery

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/Ltorre/flipper-cam-scanner/internal/config"
	"github.com/Ltorre/flipper-cam-scanner/internal/models"
	"github.com/Ltorre/flipper-cam-scanner/pkg/logger"
	"github.com/Ltorre/flipper-cam-scanner/pkg/utils"
	"golang.org/x/sync/semaphore"
)

// DiscoverDevices scans a subnet for responsive devices
func DiscoverDevices(subnet string, timeout time.Duration) ([]string, error) {
	logger.Infof("Starting network discovery on subnet: %s", subnet)

	// Parse CIDR to get all IPs
	ips, err := utils.ParseCIDR(subnet)
	if err != nil {
		return nil, fmt.Errorf("failed to parse CIDR: %w", err)
	}

	logger.Debugf("Scanning %d IP addresses", len(ips))

	// Use semaphore to limit concurrency
	ctx := context.Background()
	sem := semaphore.NewWeighted(int64(config.MaxConcurrency))

	var (
		responsiveIPs []string
		mu            sync.Mutex
		wg            sync.WaitGroup
	)

	startTime := time.Now()

	for _, ip := range ips {
		wg.Add(1)
		go func(ip string) {
			defer wg.Done()

			// Acquire semaphore
			if err := sem.Acquire(ctx, 1); err != nil {
				logger.Errorf("Failed to acquire semaphore: %v", err)
				return
			}
			defer sem.Release(1)

			// Check if any common port is open
			for _, port := range config.CommonPorts {
				if utils.IsPortOpen(ip, port, timeout) {
					logger.Debugf("Found responsive device at %s:%d", ip, port)
					mu.Lock()
					responsiveIPs = append(responsiveIPs, ip)
					mu.Unlock()
					break
				}
			}
		}(ip)
	}

	wg.Wait()
	duration := time.Since(startTime)

	logger.Infof("Discovery completed in %s. Found %d responsive devices out of %d IPs",
		utils.FormatDuration(duration), len(responsiveIPs), len(ips))

	return responsiveIPs, nil
}

// ScanSubnet performs a complete scan of a subnet and returns detailed results
func ScanSubnet(options models.ScanOptions) (*models.ScanResult, error) {
	startTime := time.Now()

	result := &models.ScanResult{
		Subnet:    options.Subnet,
		Timestamp: startTime,
		Cameras:   make([]*models.HuaweiCamera, 0),
		Errors:    make([]string, 0),
	}

	// Discover responsive IPs
	responsiveIPs, err := DiscoverDevices(options.Subnet, options.Timeout)
	if err != nil {
		return nil, fmt.Errorf("discovery failed: %w", err)
	}

	result.TotalIPs = len(responsiveIPs)
	logger.Infof("Found %d responsive devices, probing for cameras...", len(responsiveIPs))

	// Probe each responsive IP
	ctx := context.Background()
	sem := semaphore.NewWeighted(int64(options.MaxConcurrency))

	var (
		mu sync.Mutex
		wg sync.WaitGroup
	)

	for _, ip := range responsiveIPs {
		wg.Add(1)
		go func(ip string) {
			defer wg.Done()

			if err := sem.Acquire(ctx, 1); err != nil {
				logger.Errorf("Failed to acquire semaphore: %v", err)
				return
			}
			defer sem.Release(1)

			probeResult := ProbeIP(ip, options.Ports, options.Timeout)

			mu.Lock()
			if probeResult.IsCamera && probeResult.Camera != nil {
				result.Cameras = append(result.Cameras, probeResult.Camera)
				result.CamerasFound++

				// Track vendor counts
				if probeResult.Camera.Vendor == "Huawei" {
					result.HuaweiFound++
				} else if probeResult.Camera.Vendor == "Xiaomi" {
					result.XiaomiFound++
				}

				if probeResult.Camera.RTSP.Accessible || probeResult.Camera.HTTP.AuthType == "none" {
					result.Accessible++
				}

				if len(probeResult.Camera.Vulnerabilities) > 0 {
					result.Vulnerable++
				}
			}

			if probeResult.Error != nil {
				result.Errors = append(result.Errors, fmt.Sprintf("%s: %v", ip, probeResult.Error))
			}
			mu.Unlock()
		}(ip)
	}

	wg.Wait()
	result.Duration = time.Since(startTime)

	logger.Infof("Scan completed in %s. Found %d cameras (%d Huawei, %d Xiaomi)",
		utils.FormatDuration(result.Duration), result.CamerasFound, result.HuaweiFound, result.XiaomiFound)

	return result, nil
}

// ProbeIP probes a single IP address for Huawei or Xiaomi camera presence
func ProbeIP(ip string, ports []int, timeout time.Duration) models.ProbeResult {
	startTime := time.Now()

	result := models.ProbeResult{
		IP:         ip,
		IsHuawei:   false,
		IsXiaomi:   false,
		IsCamera:   false,
		Responsive: false,
		ProbeTime:  0,
	}

	// Use default ports if none specified
	if len(ports) == 0 {
		ports = config.CommonPorts
	}

	// Check which ports are open
	openPorts := utils.GetOpenPorts(ip, ports, timeout)
	if len(openPorts) == 0 {
		result.ProbeTime = time.Since(startTime)
		return result
	}

	result.Responsive = true
	logger.Debugf("IP %s has open ports: %v", ip, openPorts)

	// Try probing for Huawei camera first
	huaweiCamera, huaweiErr := ProbeHuaweiCamera(ip, openPorts, timeout)
	if huaweiErr == nil && huaweiCamera != nil {
		result.IsHuawei = true
		result.IsCamera = true
		result.Camera = huaweiCamera
		logger.Infof("Discovered Huawei camera at %s - Model: %s, Firmware: %s",
			ip, huaweiCamera.Model, huaweiCamera.Firmware)
		result.ProbeTime = time.Since(startTime)
		return result
	}

	// If not Huawei, try probing for Xiaomi camera
	xiaomiCamera, xiaomiErr := ProbeXiaomiCamera(ip, openPorts, timeout)
	if xiaomiErr == nil && xiaomiCamera != nil {
		result.IsXiaomi = true
		result.IsCamera = true
		result.Camera = xiaomiCamera
		logger.Infof("Discovered Xiaomi camera at %s - Model: %s, Firmware: %s",
			ip, xiaomiCamera.Model, xiaomiCamera.Firmware)
		result.ProbeTime = time.Since(startTime)
		return result
	}

	// Neither probe succeeded
	if huaweiErr != nil {
		result.Error = fmt.Errorf("huawei probe: %v; xiaomi probe: %v", huaweiErr, xiaomiErr)
	} else {
		result.Error = xiaomiErr
	}

	result.ProbeTime = time.Since(startTime)
	return result
}
