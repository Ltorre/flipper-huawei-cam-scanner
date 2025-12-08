package discovery

import (
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/Ltorre/flipper-cam-scanner/internal/config"
	"github.com/Ltorre/flipper-cam-scanner/internal/models"
	"github.com/Ltorre/flipper-cam-scanner/pkg/logger"
)

// ProbeHuaweiCamera probes an IP to determine if it's a Huawei camera
func ProbeHuaweiCamera(ip string, ports []int, timeout time.Duration) (*models.Camera, error) {
	camera := &models.Camera{
		IP:          ip,
		Vendor:      "Huawei",
		Status:      "unknown",
		LastChecked: time.Now(),
	}

	// Try HTTP/HTTPS ports
	var httpPort int
	for _, port := range ports {
		if port == 80 || port == 8080 || port == 443 || port == 8081 {
			httpPort = port
			camera.HTTP.Port = port
			break
		}
	}

	if httpPort == 0 {
		return nil, fmt.Errorf("no HTTP port found")
	}

	// Probe HTTP interface
	httpInfo, err := probeHTTPInterface(ip, httpPort, timeout)
	if err != nil {
		logger.Debugf("HTTP probe failed for %s:%d - %v", ip, httpPort, err)
		return nil, err
	}

	// Check if it's a Huawei device
	isHuawei := false
	for _, identifier := range config.HuaweiIdentifiers {
		if strings.Contains(httpInfo.ServerHeader, identifier) ||
			strings.Contains(httpInfo.Model, identifier) {
			isHuawei = true
			break
		}
	}

	if !isHuawei {
		return nil, fmt.Errorf("not a Huawei device")
	}

	// Populate camera info
	camera.Model = httpInfo.Model
	camera.Firmware = httpInfo.Firmware
	camera.SerialNumber = httpInfo.SerialNumber
	camera.HTTP.Accessible = httpInfo.Accessible
	camera.HTTP.AuthType = httpInfo.AuthType
	camera.HTTP.ResponseTime = httpInfo.ResponseTime
	camera.HTTP.ServerHeader = httpInfo.ServerHeader

	// Check for RTSP port
	for _, port := range ports {
		if port == config.DefaultRTSPPort {
			camera.Port = port
			break
		}
	}

	// Determine status
	if httpInfo.AuthType == "none" {
		camera.Status = "accessible"
	} else {
		camera.Status = "auth_required"
	}

	logger.Debugf("Identified Huawei camera: %s (Model: %s, FW: %s)", ip, camera.Model, camera.Firmware)

	return camera, nil
}

// probeHTTPInterface probes the HTTP interface of a device
func probeHTTPInterface(ip string, port int, timeout time.Duration) (models.HTTPInfo, error) {
	info := models.HTTPInfo{
		Accessible:   false,
		AuthRequired: false,
		Endpoints:    make([]string, 0),
	}

	client := &http.Client{
		Timeout: timeout,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}

	// Try HTTP first, then HTTPS if HTTP fails
	schemes := []string{"http", "https"}
	var lastErr error

	for _, scheme := range schemes {
		url := fmt.Sprintf("%s://%s:%d/", scheme, ip, port)

		startTime := time.Now()
		resp, err := client.Get(url)
		if err != nil {
			lastErr = err
			continue
		}
		defer resp.Body.Close()

		info.ResponseTime = time.Since(startTime)
		info.Accessible = true

		// Check for authentication requirement
		if resp.StatusCode == http.StatusUnauthorized {
			info.AuthRequired = true
			authHeader := resp.Header.Get("WWW-Authenticate")
			if strings.HasPrefix(authHeader, "Basic") {
				info.AuthType = "basic"
			} else if strings.HasPrefix(authHeader, "Digest") {
				info.AuthType = "digest"
			}
		} else {
			info.AuthType = "none"
		}

		// Extract server header
		info.ServerHeader = resp.Header.Get("Server")

		// Read response body
		body, err := io.ReadAll(resp.Body)
		if err == nil {
			bodyStr := string(body)

			// Extract model information from HTML
			if strings.Contains(bodyStr, "Huawei") || strings.Contains(bodyStr, "IPC") {
				info.Model = extractModel(bodyStr)
				info.Firmware = extractFirmware(bodyStr)
				info.SerialNumber = extractSerialNumber(bodyStr)
			}
		}

		// Try other endpoints
		for _, endpoint := range config.HuaweiHTTPEndpoints {
			endpointURL := fmt.Sprintf("%s://%s:%d%s", scheme, ip, port, endpoint)
			resp, err := client.Get(endpointURL)
			if err == nil {
				if resp.StatusCode == http.StatusOK || resp.StatusCode == http.StatusUnauthorized {
					info.Endpoints = append(info.Endpoints, endpoint)
				}
				resp.Body.Close()
			}
		}

		return info, nil
	}

	return info, fmt.Errorf("HTTP probe failed: %w", lastErr)
}

// extractModel extracts the camera model from HTML content
func extractModel(html string) string {
	// Look for common patterns
	patterns := []string{
		"IPC367", "IPC652", "IPC6325", "IPC",
	}

	htmlLower := strings.ToLower(html)
	for _, pattern := range patterns {
		if strings.Contains(htmlLower, strings.ToLower(pattern)) {
			return pattern
		}
	}

	// Try to find in title or meta tags
	if idx := strings.Index(htmlLower, "<title>"); idx != -1 {
		end := strings.Index(html[idx:], "</title>")
		if end != -1 {
			title := html[idx+7 : idx+end]
			for _, pattern := range patterns {
				if strings.Contains(strings.ToLower(title), strings.ToLower(pattern)) {
					return pattern
				}
			}
		}
	}

	return "Unknown"
}

// extractFirmware extracts firmware version from HTML content
func extractFirmware(html string) string {
	// Look for version patterns like "V3.2.1" or "3.2.1.0"
	patterns := []string{
		"Version", "version", "Firmware", "firmware", "FW", "fw",
	}

	for _, pattern := range patterns {
		if idx := strings.Index(html, pattern); idx != -1 {
			// Extract next few characters after the pattern
			snippet := html[idx:min(idx+50, len(html))]
			// Look for version number pattern
			for i := 0; i < len(snippet)-1; i++ {
				if snippet[i] >= '0' && snippet[i] <= '9' {
					version := ""
					for j := i; j < len(snippet) && (snippet[j] >= '0' && snippet[j] <= '9' || snippet[j] == '.'); j++ {
						version += string(snippet[j])
					}
					if len(version) > 3 {
						return version
					}
				}
			}
		}
	}

	return "Unknown"
}

// extractSerialNumber extracts serial number from HTML content
func extractSerialNumber(html string) string {
	patterns := []string{"Serial", "serial", "SN:", "S/N:"}

	for _, pattern := range patterns {
		if idx := strings.Index(html, pattern); idx != -1 {
			snippet := html[idx:min(idx+100, len(html))]
			// Look for alphanumeric pattern
			for i := 0; i < len(snippet); i++ {
				if snippet[i] >= 'A' && snippet[i] <= 'Z' || snippet[i] >= '0' && snippet[i] <= '9' {
					sn := ""
					for j := i; j < len(snippet) && (snippet[j] >= 'A' && snippet[j] <= 'Z' || snippet[j] >= '0' && snippet[j] <= '9'); j++ {
						sn += string(snippet[j])
					}
					if len(sn) > 8 {
						return sn
					}
				}
			}
		}
	}

	return "Unknown"
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
