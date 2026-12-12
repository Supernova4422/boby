package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Config is the configuration for the font downloader tool.
type Config struct {
	Token string
	Font  string
}

type webFontsResponse struct {
	Items []struct {
		Family string            `json:"family"`
		Files  map[string]string `json:"files"`
	} `json:"items"`
}

var fontHTTPClient = &http.Client{
	Timeout: 30 * time.Second,
}

func loadConfigFromArgs(args []string) (Config, error) {
	if len(args) < 2 {
		return Config{}, errors.New("path to key file must be given as an argument")
	}

	content, err := os.ReadFile(args[1])
	if err != nil {
		return Config{}, err
	}

	var config Config
	if err := json.Unmarshal(content, &config); err != nil {
		return Config{}, err
	}

	return config, nil
}

// GetAllWithSubstr will download all fonts that contain substr.
// All fonts are downloaded to a folder with name "substr."
func GetAllWithSubstr(token string, substr string) error {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return err
	}

	saveDir := filepath.Join(homeDir, ".fonts", "opentype", substr)
	if err := os.MkdirAll(saveDir, 0o755); err != nil {
		return err
	}

	apiURL := "https://www.googleapis.com/webfonts/v1/webfonts?key=" + url.QueryEscape(token)
	content, err := urlToString(apiURL)
	if err != nil {
		return err
	}

	var response webFontsResponse
	if err := json.Unmarshal([]byte(content), &response); err != nil {
		return err
	}

	for _, font := range response.Items {
		if !strings.Contains(strings.ToLower(font.Family), strings.ToLower(substr+" ")) {
			continue
		}
		downloadURL, contains := font.Files["regular"]
		if !contains || downloadURL == "" {
			return fmt.Errorf("regular version of font %q not found", font.Family)
		}

		destPath := filepath.Join(saveDir, font.Family+".ttf")
		if err := downloadFile(destPath, downloadURL); err != nil {
			return err
		}
	}
	return nil
}

func urlToString(targetURL string) (string, error) {
	resp, err := fontHTTPClient.Get(targetURL)
	if err != nil {
		return "", err
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("unexpected HTTP status %d", resp.StatusCode)
	}

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	return string(bodyBytes), nil
}

func downloadFile(destPath string, targetURL string) error {
	resp, err := fontHTTPClient.Get(targetURL)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("unexpected HTTP status %d downloading %s", resp.StatusCode, targetURL)
	}

	out, err := os.Create(destPath)
	if err != nil {
		return err
	}
	defer func() { _ = out.Close() }()

	_, err = io.Copy(out, resp.Body)
	return err
}

func main() {
	config, err := loadConfigFromArgs(os.Args)
	if err != nil {
		log.Fatal(err)
	}

	if err := GetAllWithSubstr(config.Token, config.Font); err != nil {
		log.Fatal(err)
	}
}
