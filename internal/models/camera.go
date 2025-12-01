package models

import (
	"time"
)

// HuaweiCamera represents a discovered Huawei IP camera with all associated metadata
type HuaweiCamera struct {
	IP           string
	Port         int
	MAC          string
	Model        string
	Firmware     string
	SerialNumber string
	Status       string // "accessible", "auth_required", "offline"

	RTSP struct {
		Accessible  bool
		Username    string
		Password    string
		StreamURL   string
		Resolution  string
		Codec       string
		StreamPaths []string // Tested paths
	}

	HTTP struct {
		Port         int
		Accessible   bool
		Username     string
		Password     string
		ResponseTime time.Duration
		ServerHeader string
		AuthType     string // "basic", "digest", "none"
	}

	Vulnerabilities []Vulnerability
	LastChecked     time.Time
}

// Vulnerability represents a security weakness found in the camera
type Vulnerability struct {
	CVE         string
	Description string
	Severity    string // "critical", "high", "medium", "low"
	Exploitable bool
	Details     map[string]interface{}
}

// ScanResult aggregates the results of a network scan
type ScanResult struct {
	TotalIPs     int
	CamerasFound int
	Accessible   int
	Vulnerable   int
	Duration     time.Duration
	Cameras      []*HuaweiCamera
	Errors       []string
	Subnet       string
	Timestamp    time.Time
}

// StreamInfo contains technical details about an RTSP stream
type StreamInfo struct {
	StreamURL    string
	VideoCodec   string
	Resolution   string
	Framerate    int
	Bitrate      int
	AudioPresent bool
	SDP          string // Session Description Protocol data
}

// HTTPInfo contains HTTP interface information
type HTTPInfo struct {
	Accessible   bool
	AuthRequired bool
	AuthType     string // "basic", "digest", "none"
	Model        string
	Firmware     string
	SerialNumber string
	ServerHeader string
	ResponseTime time.Duration
	Endpoints    []string // Discovered endpoints
}

// CameraFingerprint represents the device fingerprint
type CameraFingerprint struct {
	Model                string
	Firmware             string
	BuildDate            string
	HardwareVersion      string
	KnownVulnerabilities []string // CVE IDs
	RecommendedRTSPPaths []string
	DefaultCredentials   []Credential
}

// Credential represents a username/password pair
type Credential struct {
	Username string
	Password string
	Source   string // "default", "extracted", "brute-forced"
}

// ScanOptions contains configuration for scanning operations
type ScanOptions struct {
	Subnet         string
	Timeout        time.Duration
	MaxConcurrency int
	Ports          []int
	SkipDefaults   bool
	Verbose        bool
}

// ProbeResult contains the result of probing a single IP
type ProbeResult struct {
	IP         string
	IsHuawei   bool
	Camera     *HuaweiCamera
	Error      error
	ProbeTime  time.Duration
	Responsive bool
}
