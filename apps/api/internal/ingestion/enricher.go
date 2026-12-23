package ingestion

import (
	"net"
	"strings"
)

type ClientMetadata struct {
	Country    string `json:"country"`
	City       string `json:"city"`
	DeviceType string `json:"device_type"`
	OS         string `json:"os"`
	Browser    string `json:"browser"`
}

type Enricher interface {
	Enrich(clientIP, userAgent, headerCountry string) ClientMetadata
}

type FastEnricher struct{}

func NewEnricher() Enricher {
	return &FastEnricher{}
}

func (e *FastEnricher) Enrich(clientIP, userAgent, headerCountry string) ClientMetadata {
	meta := ClientMetadata{
		Country:    "unknown",
		City:       "",
		DeviceType: "unknown",
		OS:         "unknown",
		Browser:    "other",
	}

	// 1. Resolve Country
	if hc := strings.TrimSpace(headerCountry); hc != "" {
		meta.Country = strings.ToUpper(hc)
	} else if isLocalOrPrivateIP(clientIP) {
		meta.Country = "LOCAL"
	}

	// 2. Parse User-Agent
	ua := strings.TrimSpace(userAgent)
	if ua == "" {
		return meta
	}

	lowerUA := strings.ToLower(ua)

	// Bot detection
	if strings.Contains(lowerUA, "bot") ||
		strings.Contains(lowerUA, "spider") ||
		strings.Contains(lowerUA, "crawl") ||
		strings.Contains(lowerUA, "slurp") ||
		strings.Contains(lowerUA, "mediapartners") {
		meta.DeviceType = "bot"
		return meta
	}

	// OS & Device Detection
	meta.OS, meta.DeviceType = detectOSAndDevice(lowerUA)

	// Browser Detection (Order matters!)
	meta.Browser = detectBrowser(lowerUA)

	return meta
}

func detectOSAndDevice(lowerUA string) (string, string) {
	osName := "unknown"
	deviceType := "unknown"

	switch {
	case strings.Contains(lowerUA, "iphone"):
		osName, deviceType = "iOS", "mobile"
	case strings.Contains(lowerUA, "ipad"):
		osName, deviceType = "iOS", "tablet"
	case strings.Contains(lowerUA, "android"):
		osName = "Android"
		if strings.Contains(lowerUA, "mobile") {
			deviceType = "mobile"
		} else {
			deviceType = "tablet"
		}
	case strings.Contains(lowerUA, "macintosh"), strings.Contains(lowerUA, "mac os x"):
		osName, deviceType = "macOS", "desktop"
	case strings.Contains(lowerUA, "windows"):
		osName, deviceType = "Windows", "desktop"
	case strings.Contains(lowerUA, "linux"):
		osName, deviceType = "Linux", "desktop"
	}

	if strings.Contains(lowerUA, "tablet") {
		deviceType = "tablet"
	}
	if deviceType == "unknown" && (osName == "macOS" || osName == "Windows" || osName == "Linux") {
		deviceType = "desktop"
	}
	return osName, deviceType
}

func detectBrowser(lowerUA string) string {
	switch {
	case strings.Contains(lowerUA, "edg/"), strings.Contains(lowerUA, "edge/"):
		return "Edge"
	case strings.Contains(lowerUA, "chrome"), strings.Contains(lowerUA, "crios"):
		return "Chrome"
	case strings.Contains(lowerUA, "firefox"), strings.Contains(lowerUA, "fxios"):
		return "Firefox"
	case strings.Contains(lowerUA, "safari") && !strings.Contains(lowerUA, "chrome") && !strings.Contains(lowerUA, "android"):
		return "Safari"
	default:
		return "other"
	}
}

func isLocalOrPrivateIP(ipStr string) bool {
	ipStr = strings.TrimSpace(ipStr)
	if ipStr == "" || ipStr == "127.0.0.1" || ipStr == "::1" || ipStr == "localhost" {
		return true
	}

	// Strip port if present
	if host, _, err := net.SplitHostPort(ipStr); err == nil {
		ipStr = host
	}

	parsedIP := net.ParseIP(ipStr)
	if parsedIP == nil {
		return false
	}

	if parsedIP.IsLoopback() || parsedIP.IsPrivate() || parsedIP.IsUnspecified() || parsedIP.IsLinkLocalUnicast() {
		return true
	}

	return false
}
