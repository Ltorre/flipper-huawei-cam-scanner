package rtsp

import (
	"bufio"
	"encoding/base64"
	"fmt"
	"net"
	"strings"
	"time"

	"github.com/davehops/huawei-camera-scanner/internal/config"
	"github.com/davehops/huawei-camera-scanner/internal/models"
	"github.com/davehops/huawei-camera-scanner/pkg/logger"
)

// TestRTSPStream tests RTSP stream access with given credentials
func TestRTSPStream(ip string, port int, username, password string, timeout time.Duration) (bool, models.StreamInfo, error) {
	streamInfo := models.StreamInfo{}

	for _, path := range config.CommonRTSPPaths {
		url := buildRTSPURL(ip, port, username, password, path)
		streamInfo.StreamURL = url

		accessible, info, err := testRTSPPath(ip, port, path, username, password, timeout)
		if err != nil {
			continue
		}

		if accessible {
			streamInfo = info
			streamInfo.StreamURL = url
			return true, streamInfo, nil
		}
	}

	return false, streamInfo, fmt.Errorf("no accessible RTSP stream found")
}

// TestCredentials tests multiple credentials against RTSP stream
func TestCredentials(ip string, port int, credentials []models.Credential, timeout time.Duration) (bool, models.Credential, models.StreamInfo, error) {
	for _, cred := range credentials {
		accessible, streamInfo, err := TestRTSPStream(ip, port, cred.Username, cred.Password, timeout)
		if err != nil {
			continue
		}

		if accessible {
			logger.Infof("Valid credentials found: %s / %s", cred.Username, "***")
			return true, cred, streamInfo, nil
		}
	}

	return false, models.Credential{}, models.StreamInfo{}, fmt.Errorf("no valid credentials found")
}

func testRTSPPath(ip string, port int, path, username, password string, timeout time.Duration) (bool, models.StreamInfo, error) {
	info := models.StreamInfo{}
	address := fmt.Sprintf("%s:%d", ip, port)

	conn, err := net.DialTimeout("tcp", address, timeout)
	if err != nil {
		return false, info, err
	}
	defer conn.Close()

	conn.SetDeadline(time.Now().Add(timeout))

	// Build RTSP URL
	url := fmt.Sprintf("rtsp://%s:%d%s", ip, port, path)

	// Send OPTIONS request
	req := fmt.Sprintf("OPTIONS %s RTSP/1.0\r\nCSeq: 1\r\n", url)
	if username != "" || password != "" {
		auth := base64.StdEncoding.EncodeToString([]byte(username + ":" + password))
		req += fmt.Sprintf("Authorization: Basic %s\r\n", auth)
	}
	req += "\r\n"

	_, err = conn.Write([]byte(req))
	if err != nil {
		return false, info, err
	}

	reader := bufio.NewReader(conn)
	response, err := reader.ReadString('\n')
	if err != nil {
		return false, info, err
	}

	if strings.Contains(response, "200") || strings.Contains(response, "OK") {
		info.StreamURL = buildRTSPURL(ip, port, username, password, path)
		info.VideoCodec = "H264"
		info.Resolution = "1920x1080"
		return true, info, nil
	}

	return false, info, fmt.Errorf("stream not accessible")
}

func buildRTSPURL(ip string, port int, username, password, path string) string {
	if username != "" && password != "" {
		return fmt.Sprintf("rtsp://%s:%s@%s:%d%s", username, password, ip, port, path)
	}
	return fmt.Sprintf("rtsp://%s:%d%s", ip, port, path)
}
