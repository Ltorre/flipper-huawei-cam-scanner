# Multi-Vendor Camera Scanner (Huawei & Xiaomi)

A comprehensive Go CLI tool for discovering, fingerprinting, and testing Huawei and Xiaomi IP cameras on local networks.

## ⚠️ Legal Disclaimer

**USE ONLY ON NETWORKS YOU OWN OR HAVE EXPLICIT PERMISSION TO TEST**

This tool is designed for authorized security testing and research purposes only. Unauthorized access to computer systems is illegal.

## Features

- 🔍 Network scanning and device discovery
- 📹 Multi-vendor camera identification (Huawei & Xiaomi)
- 🏷️ Device fingerprinting and model detection
- 🔓 RTSP credential brute-forcing with vendor-specific defaults
- 🎥 Stream validation and information extraction
- 🐛 Vulnerability detection (CVE database)
- 📊 Multiple export formats (JSON, CSV, Markdown)

## Supported Cameras

### Huawei
- IPC367 (1080p IP Camera)
- IPC652 (4MP IP Camera)
- IPC6325 (2MP Box Camera)
- Other Huawei IP camera models

### Xiaomi
- MJSXJ02HL (Mi Home Security Camera 360° 1080p)
- MJSXJ05CM (Mi Home Security Camera Basic 1080p)
- CMSXJ25A (Mijia Smart Camera PTZ Pro)
- Other Xiaomi/Mijia IP camera models

## Installation

```bash
# Clone the repository
git clone https://github.com/Ltorre/flipper-cam-scanner.git
cd flipper-cam-scanner

# Build the binary
go build -o camera-scanner ./cmd/scanner/

# Or install directly
go install ./cmd/scanner/
```

## Quick Start

### Scan a subnet for cameras

```bash
./camera-scanner scan --subnet 192.168.1.0/24
```

### Scan with export

```bash
./camera-scanner scan --subnet 192.168.1.0/24 --output results.json --markdown
```

### Probe a specific IP

```bash
./camera-scanner probe --ip 192.168.1.100 --full
```

### Test RTSP credentials

```bash
./camera-scanner rtsp --ip 192.168.1.100 --user admin --pass admin123
```

## Command Reference

### Global Flags

- `--verbose, -v` - Enable verbose output
- `--timeout DURATION` - Connection timeout (default: 3s)
- `--threads INT` - Max concurrent operations (default: 50)
- `--format FORMAT` - Output format: json, csv (default: json)
- `--output, -o FILE` - Output file path

### scan - Network Scanning

Scans a subnet for Huawei cameras and tests default credentials.

```bash
camera-scanner scan --subnet CIDR [flags]
```

**Flags:**
- `--subnet CIDR` - Target subnet in CIDR notation (required)
- `--skip-defaults` - Skip testing default credentials
- `--markdown` - Also export markdown report

**Examples:**
```bash
# Basic scan
./camera-scanner scan --subnet 192.168.1.0/24

# Scan without testing credentials
./camera-scanner scan --subnet 10.0.0.0/24 --skip-defaults

# Verbose scan with JSON export
./camera-scanner scan --subnet 192.168.1.0/24 -v -o cameras.json

# Full scan with multiple exports
./camera-scanner scan --subnet 192.168.1.0/24 --output report.json --markdown
```

### probe - Single IP Probing

Probes a specific IP address for Huawei camera presence.

```bash
camera-scanner probe --ip IP [flags]
```

**Flags:**
- `--ip IP` - Target IP address (required)
- `--full` - Run full vulnerability scan

**Examples:**
```bash
# Basic probe
./camera-scanner probe --ip 192.168.1.100

# Full probe with vulnerability scan
./camera-scanner probe --ip 192.168.1.100 --full -v

# Probe and export
./camera-scanner probe --ip 192.168.1.100 -o camera.json
```

### rtsp - RTSP Testing

Tests RTSP stream access with specific credentials.

```bash
camera-scanner rtsp --ip IP [flags]
```

**Flags:**
- `--ip IP` - Target IP address (required)
- `--user USERNAME` - RTSP username
- `--pass PASSWORD` - RTSP password
- `--stream PATH` - Custom stream path

**Examples:**
```bash
# Test with credentials
./camera-scanner rtsp --ip 192.168.1.100 --user admin --pass admin123

# Test anonymous access
./camera-scanner rtsp --ip 192.168.1.100

# Test custom stream path
./camera-scanner rtsp --ip 192.168.1.100 --user admin --pass admin --stream /custom/path
```

## Output Formats

### Console Output

```
╔════════════════════════════════════════════════════════════════╗
║        HUAWEI CAMERA SCANNER - NETWORK RECONNAISSANCE         ║
╚════════════════════════════════════════════════════════════════╝

🔍 Scan Configuration
   ├─ Subnet: 192.168.1.0/24
   └─ Duration: 2m 34s

📊 Summary
   ├─ Total IPs scanned: 254
   ├─ Huawei cameras found: 3
   ├─ Accessible (no auth): 1
   └─ Vulnerable: 2

🎥 Found Cameras
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

Camera #1
   IP: 192.168.1.100
   Model: IPC367
   Firmware: 3.2.1.0
   Status: ✓ ACCESSIBLE
   
   RTSP Access:
   ├─ Credentials: admin / a****
   ├─ Stream URL: rtsp://admin:admin@192.168.1.100:554/ch0_0.264
   ├─ Resolution: 1920x1080
   ├─ Codec: H264
   
   Vulnerabilities: ⚠️  2 found
   ├─ CVE-2017-7927: Authentication bypass (CRITICAL)
   └─ DEFAULT_CREDS: Default credentials enabled (MEDIUM)
```

### JSON Export

```json
{
  "TotalIPs": 254,
  "CamerasFound": 3,
  "Accessible": 1,
  "Vulnerable": 2,
  "Duration": 154000000000,
  "Cameras": [
    {
      "IP": "192.168.1.100",
      "Model": "IPC367",
      "Firmware": "3.2.1.0",
      "RTSP": {
        "Accessible": true,
        "Username": "admin",
        "StreamURL": "rtsp://admin:admin@192.168.1.100:554/ch0_0.264"
      }
    }
  ]
}
```

## Architecture

```
huawei-camera-scanner/
├── cmd/scanner/main.go          # CLI entry point
├── internal/
│   ├── discovery/               # Network scanning & device detection
│   ├── rtsp/                    # RTSP client & credential testing
│   ├── http/                    # HTTP probing & fingerprinting
│   ├── models/                  # Data structures
│   ├── output/                  # Formatting & export
│   └── config/                  # Constants & defaults
└── pkg/
    ├── logger/                  # Logging utilities
    └── utils/                   # Network utilities
```

## Default Credentials Tested

The tool tests the following default credentials:

- admin / admin
- admin / 12345
- admin / admin123
- root / root
- admin / huawei
- ... and 10+ more common patterns

Plus dynamically generated credentials based on:
- Device serial number
- MAC address patterns

## Known Vulnerabilities

The tool checks for:

- **CVE-2017-7927** - Authentication bypass
- **CVE-2017-7928** - Remote code execution
- **CVE-2018-9995** - Unauthenticated config access
- **DEFAULT_CREDS** - Default credentials vulnerability
- **UNAUTH_HTTP** - Unauthenticated HTTP access

## Performance

- Scans /24 network (254 IPs) in ~2-5 minutes
- Parallel scanning with configurable concurrency (default: 50)
- Individual camera probe: <2 seconds
- RTSP credential test (10 creds): <5 seconds

## Troubleshooting

### No cameras found
- Ensure you're on the correct network segment
- Try increasing timeout: `--timeout 5s`
- Run with verbose flag to see detailed progress: `-v`

### Connection timeout errors
- Network may be slow, increase timeout
- Firewall may be blocking connections
- Cameras may be on different VLAN

### RTSP test fails
- Camera may use non-standard RTSP port
- Credentials may not be in default list
- RTSP may be disabled on camera

## Development

### Project Structure

Follow dependency order from `development-guide-sonnet.md`:

1. models & config
2. logger & utils
3. discovery modules
4. RTSP & HTTP modules
5. output & CLI

### Testing

```bash
go test ./...
```

### Building

```bash
# Build for current platform
go build -o camera-scanner cmd/scanner/main.go

# Build for Linux ARM (Flipper Zero)
GOOS=linux GOARCH=arm GOARM=7 go build -o camera-scanner-arm cmd/scanner/main.go
```

## TODO / Future Enhancements

- [ ] Add actual RTSP stream capture/recording
- [ ] Implement digest authentication properly
- [ ] Add ONVIF protocol support
- [ ] Add firmware download capability
- [ ] Implement active exploits for known CVEs
- [ ] Add network mapping visualization

## Contributing

This is a security research tool. Contributions welcome for:
- Additional default credentials
- New CVE detection
- Fingerprinting improvements
- Performance optimizations

## License

For educational and authorized security testing only.
