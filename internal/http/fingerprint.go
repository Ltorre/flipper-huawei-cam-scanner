package http

import (
	"github.com/davehops/huawei-camera-scanner/internal/config"
	"github.com/davehops/huawei-camera-scanner/internal/models"
)

// FingerprintCamera fingerprints a camera based on HTTP responses
func FingerprintCamera(camera *models.HuaweiCamera) models.CameraFingerprint {
	fingerprint := models.CameraFingerprint{
		Model:                camera.Model,
		Firmware:             camera.Firmware,
		HardwareVersion:      "Unknown",
		BuildDate:            "Unknown",
		KnownVulnerabilities: []string{},
		RecommendedRTSPPaths: config.CommonRTSPPaths,
		DefaultCredentials:   []models.Credential{},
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

	// Add model-specific RTSP paths
	if modelInfo, ok := config.DeviceModels[camera.Model]; ok {
		fingerprint.RecommendedRTSPPaths = modelInfo.DefaultRTSPPaths
		for _, cve := range modelInfo.KnownVulnerabilities {
			fingerprint.KnownVulnerabilities = append(fingerprint.KnownVulnerabilities, cve)
		}
	}

	return fingerprint
}
