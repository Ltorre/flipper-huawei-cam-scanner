package http

import (
	"github.com/Ltorre/flipper-cam-scanner/internal/config"
	"github.com/Ltorre/flipper-cam-scanner/internal/models"
)

// FingerprintCamera fingerprints a camera based on HTTP responses
func FingerprintCamera(camera *models.Camera) models.CameraFingerprint {
	fingerprint := models.CameraFingerprint{
		Model:                camera.Model,
		Firmware:             camera.Firmware,
		HardwareVersion:      "Unknown",
		BuildDate:            "Unknown",
		KnownVulnerabilities: []string{},
		RecommendedRTSPPaths: []string{},
		DefaultCredentials:   []models.Credential{},
	}

	// Set default RTSP paths based on vendor
	if camera.Vendor == "Huawei" {
		fingerprint.RecommendedRTSPPaths = config.CommonRTSPPaths
	} else if camera.Vendor == "Xiaomi" {
		fingerprint.RecommendedRTSPPaths = config.XiaomiRTSPPaths
	} else {
		fingerprint.RecommendedRTSPPaths = config.CommonRTSPPaths
	}

	// Check for known vulnerabilities based on firmware version
	for cveID, vuln := range config.KnownVulnerabilities {
		for _, fw := range vuln.Firmware {
			if fw == "*" || fw == camera.Firmware {
				fingerprint.KnownVulnerabilities = append(fingerprint.KnownVulnerabilities, cveID)
				break
			}
		}
	}

	// Add model-specific RTSP paths and vulnerabilities
	if modelInfo, ok := config.DeviceModels[camera.Model]; ok {
		if len(modelInfo.DefaultRTSPPaths) > 0 {
			fingerprint.RecommendedRTSPPaths = modelInfo.DefaultRTSPPaths
		}
		for _, cve := range modelInfo.KnownVulnerabilities {
			fingerprint.KnownVulnerabilities = append(fingerprint.KnownVulnerabilities, cve)
		}
	}

	return fingerprint
}
