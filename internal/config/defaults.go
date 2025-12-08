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

// XiaomiRTSPPaths lists the common RTSP stream paths for Xiaomi cameras
var XiaomiRTSPPaths = []string{
	"/live/ch00_0",
	"/live/ch00_1",
	"/live/ch1",
	"/video/mjpeg.cgi",
	"/",
	"/stream",
	"/stream0",
	"/live",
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

// XiaomiHTTPEndpoints lists the HTTP endpoints to probe for Xiaomi cameras
var XiaomiHTTPEndpoints = []string{
	"/",
	"/cgi-bin/status",
	"/cgi-bin/Config.cgi",
	"/cgi-bin/Config.cgi?action=get&property=all",
	"/cgi-bin/currentpic.cgi",
	"/cgi-bin/mjpeg",
	"/api/status",
	"/api/info",
	"/api/device",
	"/login",
	"/home",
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

// XiaomiIdentifiers contains strings that identify Xiaomi devices in HTTP responses
var XiaomiIdentifiers = []string{
	"Xiaomi",
	"xiaomi",
	"XiaoMi",
	"XIAOMI",
	"Mi Home",
	"mihome",
	"MiCamera",
	"Ants",
	"chuangmi",
	"Chuangmi",
	"CHUANGMI",
	"chuangmi_",
	"mijia",
	"Mijia",
	"MJSXJ",
	"imilab",
	"iMiLab",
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

// XiaomiDefaultCredentials contains common default credentials for Xiaomi cameras
var XiaomiDefaultCredentials = []struct {
	Username string
	Password string
	Notes    string
}{
	{"admin", "admin", "Most common default"},
	{"admin", "", "No password"},
	{"admin", "12345", "Common numeric"},
	{"admin", "1234", "Short numeric"},
	{"admin", "123456", "Common numeric"},
	{"root", "root", "Root access"},
	{"root", "", "Root no password"},
	{"", "", "Anonymous access"},
	{"admin", "xiaomi", "Xiaomi specific"},
	{"admin", "mijia", "Mijia specific"},
	{"admin", "password", "Common pattern"},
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
	Vendor               string
	Description          string
	DefaultRTSPPaths     []string
	KnownVulnerabilities []string
}{
	"IPC367": {
		Model:                "Huawei IPC367",
		Vendor:               "Huawei",
		Description:          "1080p IP Camera",
		DefaultRTSPPaths:     []string{"/ch0_0.264", "/stream0"},
		KnownVulnerabilities: []string{"CVE-2017-7927", "CVE-2017-7928"},
	},
	"IPC652": {
		Model:                "Huawei IPC652",
		Vendor:               "Huawei",
		Description:          "4MP IP Camera",
		DefaultRTSPPaths:     []string{"/ch0_0.h264", "/live0"},
		KnownVulnerabilities: []string{"CVE-2018-9995"},
	},
	"IPC6325": {
		Model:                "Huawei IPC6325",
		Vendor:               "Huawei",
		Description:          "2MP Box Camera",
		DefaultRTSPPaths:     []string{"/streaming/channels/1", "/h264/ch1/main/av_stream"},
		KnownVulnerabilities: []string{},
	},
	"MJSXJ02HL": {
		Model:                "Xiaomi MJSXJ02HL",
		Vendor:               "Xiaomi",
		Description:          "Mi Home Security Camera 360° 1080p",
		DefaultRTSPPaths:     []string{"/live/ch00_0", "/live/ch00_1"},
		KnownVulnerabilities: []string{"DEFAULT_CREDS"},
	},
	"MJSXJ05CM": {
		Model:                "Xiaomi MJSXJ05CM",
		Vendor:               "Xiaomi",
		Description:          "Mi Home Security Camera Basic 1080p",
		DefaultRTSPPaths:     []string{"/live/ch00_0"},
		KnownVulnerabilities: []string{"DEFAULT_CREDS"},
	},
	"CMSXJ25A": {
		Model:                "Xiaomi CMSXJ25A",
		Vendor:               "Xiaomi",
		Description:          "Mijia Smart Camera PTZ Pro",
		DefaultRTSPPaths:     []string{"/live/ch1", "/stream"},
		KnownVulnerabilities: []string{},
	},
	"chuangmi_camera": {
		Model:                "Xiaomi Chuangmi Camera",
		Vendor:               "Xiaomi",
		Description:          "Chuangmi IP Camera (multiple models)",
		DefaultRTSPPaths:     []string{"/live/ch00_0", "/live/ch00_1", "/stream"},
		KnownVulnerabilities: []string{"DEFAULT_CREDS"},
	},
}
