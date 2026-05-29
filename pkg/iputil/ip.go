// Package iputil provides utilities for IP address operations.
package iputil

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

var httpClient = &http.Client{Timeout: 10 * time.Second}

// IPProvider describes a public service used to retrieve the machine's public IP.
type IPProvider struct {
	// Name is the human-readable label shown in the UI.
	Name string
	// URL is the endpoint to query.
	URL string
	// IsJSON indicates whether the response body is JSON with an "ip" field.
	IsJSON bool
}

// IPProviders is the ordered list of supported IP lookup services.
var IPProviders = []IPProvider{
	{Name: "ipinfo.io", URL: "https://ipinfo.io/ip", IsJSON: false},
	{Name: "ifconfig.me", URL: "https://ifconfig.me/ip", IsJSON: false},
	{Name: "icanhazip.com", URL: "https://ipv4.icanhazip.com", IsJSON: false},
	{Name: "ipify.org", URL: "https://api.ipify.org?format=json", IsJSON: true}, // 国外的
}

// PublicIP returns the current machine's public IPv4 address.
// It tries all providers in order and returns the first success.
func PublicIP() (string, error) {
	var lastErr error
	for _, p := range IPProviders {
		ip, err := fetchIP(p.URL, p.IsJSON)
		if err != nil {
			lastErr = err
			continue
		}
		return ip, nil
	}
	return "", fmt.Errorf("all IP providers failed, last error: %w", lastErr)
}

// FetchIPByName fetches the public IP using the provider with the given name.
// Returns an error if no provider with that name is found.
func FetchIPByName(name string) (string, error) {
	for _, p := range IPProviders {
		if p.Name == name {
			return fetchIP(p.URL, p.IsJSON)
		}
	}
	return "", fmt.Errorf("unknown IP provider: %s", name)
}

type ipResponse struct {
	IP string `json:"ip"`
}

func fetchIP(url string, isJSON bool) (string, error) {
	resp, err := httpClient.Get(url)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	if !isJSON {
		return strings.TrimSpace(string(body)), nil
	}

	var r ipResponse
	if err := json.Unmarshal(body, &r); err != nil {
		return "", fmt.Errorf("parse response from %s: %w", url, err)
	}
	if r.IP == "" {
		return "", fmt.Errorf("empty IP in response from %s", url)
	}
	return r.IP, nil
}
