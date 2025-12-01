package config

import "time"

const (
	// DefaultRTSPPort is the standard RTSP port
	DefaultRTSPPort = 554

	// DefaultHTTPPort is the standard HTTP port
	DefaultHTTPPort = 80

	// DefaultHTTPSPort is the standard HTTPS port
	DefaultHTTPSPort = 443

	// DefaultTimeout is the default connection timeout
	DefaultTimeout = 3 * time.Second

	// MaxConcurrency is the maximum number of concurrent operations
	MaxConcurrency = 50

	// RTSPConnectTimeout is the timeout for RTSP connections
	RTSPConnectTimeout = 3 * time.Second

	// HTTPConnectTimeout is the timeout for HTTP connections
	HTTPConnectTimeout = 2 * time.Second

	// Version is the application version
	Version = "1.0.0"

	// AppName is the application name
	AppName = "Huawei Camera Scanner"
)

// CommonPorts lists the ports commonly used by Huawei cameras
var CommonPorts = []int{80, 443, 554, 8080, 8081, 37777, 37778}

// CommonRTSPPaths lists the common RTSP stream paths for Huawei cameras
var CommonRTSPPaths = []string{
	"/ch0_0.264",
	"/ch0_0.h264",
	"/stream0",
	"/stream",
	"/live0",
	"/live1",
	"/profile1/media.smp",
	"/streaming/channels/1",
	"/streaming/channels/101",
	"/h264/ch1/main/av_stream",
	"/h264/ch1/sub/av_stream",
	"/video.h264",
	"/cam/realmonitor",
	"/mpeg4",
}

// HuaweiHTTPEndpoints lists the HTTP endpoints to probe for Huawei cameras
var HuaweiHTTPEndpoints = []string{
	"/",
	"/cgi-bin/api.cgi?action=getConfig",
	"/cgi-bin/api.cgi?action=getDeviceInfo",
	"/cgi-bin/api.cgi?action=startPreview",
	"/cgi-bin/web/overview.html",
	"/index.html",
	"/web/overview.html",
	"/doc/page/login.asp",
	"/ISAPI/System/deviceInfo",
	"/onvif/device_service",
}

// HuaweiIdentifiers contains strings that identify Huawei devices in HTTP responses
var HuaweiIdentifiers = []string{
	"Huawei",
	"huawei",
	"gsoap/2.8",
	"ipcamera",
	"IPCamera",
	"HuaWei",
	"HUAWEI",
	"IPC",
}

// DefaultCredentials contains common default credentials for Huawei cameras
var DefaultCredentials = []struct {
	Username string
	Password string
	Notes    string
}{
	{"admin", "admin", "Most common default"},
	{"admin", "12345", "Common variant"},
	{"admin", "admin123", "Common variant"},
	{"admin", "admin@123", "Common variant"},
	{"admin", "123456", "Common variant"},
	{"admin", "", "No password"},
	{"root", "root", "Root access"},
	{"root", "12345", "Root with numeric"},
	{"root", "admin", "Root with admin password"},
	{"guest", "guest", "Guest account"},
	{"guest", "12345", "Guest with numeric"},
	{"", "", "Anonymous access"},
	{"admin", "huawei", "Huawei specific"},
	{"huawei", "huawei", "Huawei specific"},
	{"admin", "HuaWei123", "Huawei variant"},
	{"admin", "Admin123", "Common pattern"},
	{"user", "user", "User account"},
	{"test", "test", "Test account"},
	{"default", "default", "Default account"},
}

// KnownVulnerabilities contains CVE information for Huawei cameras
var KnownVulnerabilities = map[string]struct {
	CVE         string
	Description string
	Severity    string
	Firmware    []string // Affected firmware versions
}{
	"CVE-2017-7927": {
		CVE:         "CVE-2017-7927",
		Description: "Authentication bypass via crafted HTTP request",
		Severity:    "critical",
		Firmware:    []string{"3.0.0", "3.1.0", "3.2.0"},
	},
	"CVE-2017-7928": {
		CVE:         "CVE-2017-7928",
		Description: "Remote code execution via CGI injection",
		Severity:    "critical",
		Firmware:    []string{"3.0.0", "3.1.0", "3.2.0", "3.2.1"},
	},
	"CVE-2018-9995": {
		CVE:         "CVE-2018-9995",
		Description: "Unauthenticated configuration access",
		Severity:    "high",
		Firmware:    []string{"3.2.0", "3.2.1", "4.0.0"},
	},
	"DEFAULT_CREDS": {
		CVE:         "DEFAULT_CREDS",
		Description: "Default credentials enabled",
		Severity:    "medium",
		Firmware:    []string{"*"},
	},
}

// DeviceModels maps model identifiers to device information
var DeviceModels = map[string]struct {
	Model                string
	Description          string
	DefaultRTSPPaths     []string
	KnownVulnerabilities []string
}{
	"IPC367": {
		Model:                "Huawei IPC367",
		Description:          "1080p IP Camera",
		DefaultRTSPPaths:     []string{"/ch0_0.264", "/stream0"},
		KnownVulnerabilities: []string{"CVE-2017-7927", "CVE-2017-7928"},
	},
	"IPC652": {
		Model:                "Huawei IPC652",
		Description:          "4MP IP Camera",
		DefaultRTSPPaths:     []string{"/ch0_0.h264", "/live0"},
		KnownVulnerabilities: []string{"CVE-2018-9995"},
	},
	"IPC6325": {
		Model:                "Huawei IPC6325",
		Description:          "2MP Box Camera",
		DefaultRTSPPaths:     []string{"/streaming/channels/1", "/h264/ch1/main/av_stream"},
		KnownVulnerabilities: []string{},
	},
}
