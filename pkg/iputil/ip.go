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

var client = &http.Client{Timeout: 10 * time.Second}

type ipResponse struct {
	IP string `json:"ip"`
}

// PublicIP returns the current machine's public IPv4 address.
// It tries multiple providers in order and returns the first success.
func PublicIP() (string, error) {
	providers := []struct {
		url  string
		json bool
	}{
		{"https://ipv4.icanhazip.com", false},
		{"https://ifconfig.me/", false},
		{"https://ipinfo.io/ip ", false},
	}

	var lastErr error
	for _, p := range providers {
		ip, err := fetchIP(p.url, p.json)
		if err != nil {
			lastErr = err
			continue
		}
		return ip, nil
	}
	return "", fmt.Errorf("all IP providers failed, last error: %w", lastErr)
}

func fetchIP(url string, isJSON bool) (string, error) {
	resp, err := client.Get(url)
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
