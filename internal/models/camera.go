package models

import (
	"time"
)

// Camera represents a discovered IP camera (Huawei or Xiaomi) with all associated metadata
type Camera struct {
	IP           string
	Port         int
	MAC          string
	Vendor       string // "Huawei", "Xiaomi", "Unknown"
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

// HuaweiCamera is an alias for backward compatibility
type HuaweiCamera = Camera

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
	HuaweiFound  int
	XiaomiFound  int
	Accessible   int
	Vulnerable   int
	Duration     time.Duration
	Cameras      []*Camera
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
	IsHuawei   bool // Deprecated: use IsCamera and check Vendor field
	IsXiaomi   bool // New field for Xiaomi detection
	IsCamera   bool // True if any camera vendor detected
	Camera     *Camera
	Error      error
	ProbeTime  time.Duration
	Responsive bool
}
