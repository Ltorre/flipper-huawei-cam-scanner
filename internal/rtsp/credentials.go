package rtsp

import (
	"github.com/Ltorre/flipper-cam-scanner/internal/config"
	"github.com/Ltorre/flipper-cam-scanner/internal/models"
)

// GetDefaultCredentials returns the list of default credentials to test
func GetDefaultCredentials() []models.Credential {
	return []models.Credential{
		{Username: "admin", Password: "admin", Source: "default"},
		{Username: "admin", Password: "12345", Source: "default"},
		{Username: "admin", Password: "admin123", Source: "default"},
		{Username: "admin", Password: "admin@123", Source: "default"},
		{Username: "admin", Password: "123456", Source: "default"},
		{Username: "admin", Password: "", Source: "default"},
		{Username: "root", Password: "root", Source: "default"},
		{Username: "root", Password: "12345", Source: "default"},
		{Username: "root", Password: "admin", Source: "default"},
		{Username: "guest", Password: "guest", Source: "default"},
		{Username: "guest", Password: "12345", Source: "default"},
		{Username: "", Password: "", Source: "default"},
		{Username: "admin", Password: "huawei", Source: "default"},
		{Username: "huawei", Password: "huawei", Source: "default"},
		{Username: "admin", Password: "HuaWei123", Source: "default"},
		{Username: "admin", Password: "Admin123", Source: "default"},
		{Username: "admin", Password: "xiaomi", Source: "default"},
		{Username: "admin", Password: "mijia", Source: "default"},
		{Username: "user", Password: "user", Source: "default"},
		{Username: "test", Password: "test", Source: "default"},
		{Username: "default", Password: "default", Source: "default"},
	}
}

// GetCredentialsByVendorAndModel returns vendor and model-specific credentials
func GetCredentialsByVendorAndModel(vendor, model string) []models.Credential {
	// Start with default credentials
	creds := GetDefaultCredentials()

	// Add vendor-specific credentials
	if vendor == "Huawei" {
		for _, c := range config.DefaultCredentials {
			creds = append(creds, models.Credential{
				Username: c.Username,
				Password: c.Password,
				Source:   "vendor-specific",
			})
		}
	} else if vendor == "Xiaomi" {
		for _, c := range config.XiaomiDefaultCredentials {
			creds = append(creds, models.Credential{
				Username: c.Username,
				Password: c.Password,
				Source:   "vendor-specific",
			})
		}
	}

	return creds
}

// GetCredentialsByModel returns model-specific credentials (deprecated, use GetCredentialsByVendorAndModel)
func GetCredentialsByModel(model string) []models.Credential {
	// Return default credentials plus any model-specific ones
	creds := GetDefaultCredentials()

	// Add model-specific credentials if known
	// This can be expanded based on research

	return creds
}

// GenerateCredentialsFromSerial generates potential credentials from serial number
func GenerateCredentialsFromSerial(serial string) []models.Credential {
	if serial == "" || serial == "Unknown" {
		return nil
	}

	creds := []models.Credential{}

	// Last 6 digits of serial
	if len(serial) >= 6 {
		last6 := serial[len(serial)-6:]
		creds = append(creds, models.Credential{
			Username: "admin",
			Password: last6,
			Source:   "serial-derived",
		})
	}

	// Last 4 digits
	if len(serial) >= 4 {
		last4 := serial[len(serial)-4:]
		creds = append(creds, models.Credential{
			Username: "admin",
			Password: last4,
			Source:   "serial-derived",
		})
	}

	// Entire serial
	creds = append(creds, models.Credential{
		Username: "admin",
		Password: serial,
		Source:   "serial-derived",
	})

	return creds
}

// GenerateCredentialsFromMAC generates potential credentials from MAC address
func GenerateCredentialsFromMAC(mac string) []models.Credential {
	if mac == "" {
		return nil
	}

	creds := []models.Credential{}

	// Remove colons and dashes
	mac = ""
	for _, r := range mac {
		if r != ':' && r != '-' {
			mac += string(r)
		}
	}

	// Last 6 characters
	if len(mac) >= 6 {
		last6 := mac[len(mac)-6:]
		creds = append(creds, models.Credential{
			Username: "admin",
			Password: last6,
			Source:   "mac-derived",
		})
	}

	return creds
}
