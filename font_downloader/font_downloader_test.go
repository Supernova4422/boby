package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestLoadConfigFromArgs(t *testing.T) {
	if _, err := loadConfigFromArgs([]string{"font_downloader"}); err == nil {
		t.Fatalf("expected error when config path argument is missing")
	}

	cfgPath := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(cfgPath, []byte(`{"Token":"abc","Font":"noto"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, err := loadConfigFromArgs([]string{"font_downloader", cfgPath})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Token != "abc" || cfg.Font != "noto" {
		t.Fatalf("unexpected config: %+v", cfg)
	}
}

func TestDownloadFileChecksStatus(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/ok" {
			_, _ = w.Write([]byte("fontdata"))
			return
		}
		http.Error(w, "not found", http.StatusNotFound)
	}))
	defer srv.Close()

	dir := t.TempDir()
	okPath := filepath.Join(dir, "ok.ttf")
	if err := downloadFile(okPath, srv.URL+"/ok"); err != nil {
		t.Fatalf("expected 200 download to succeed, got: %v", err)
	}
	got, err := os.ReadFile(okPath)
	if err != nil || string(got) != "fontdata" {
		t.Fatalf("unexpected downloaded file content: %q (err=%v)", string(got), err)
	}

	badPath := filepath.Join(dir, "bad.ttf")
	if err := downloadFile(badPath, srv.URL+"/missing"); err == nil {
		t.Fatalf("expected non-200 status to return an error")
	}
}
