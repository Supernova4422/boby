package discordservice

import (
	"os"
	"path/filepath"
	"testing"
)

func TestGetConfigEnvTokenWithoutFile(t *testing.T) {
	t.Setenv("DISCORD_TOKEN", "env-secret-token")
	t.Setenv("DISCORD_ERROR_CHANNEL_IDS", "111, 222")

	cfgPath := filepath.Join(t.TempDir(), "bot_config.json")
	cfg, err := getConfig(cfgPath)
	if err != nil {
		t.Fatalf("expected env-only config to succeed, got error: %v", err)
	}
	if cfg.Token != "env-secret-token" {
		t.Fatalf("got token %q, want %q", cfg.Token, "env-secret-token")
	}
	if len(cfg.ChannelIDsToReportErrorsTo) != 2 || cfg.ChannelIDsToReportErrorsTo[0] != "111" || cfg.ChannelIDsToReportErrorsTo[1] != "222" {
		t.Fatalf("unexpected channels: %#v", cfg.ChannelIDsToReportErrorsTo)
	}
	if _, err := os.Stat(cfgPath); !os.IsNotExist(err) {
		t.Fatalf("expected no demo file to be created when DISCORD_TOKEN is set")
	}
}

func TestGetConfigEnvOverridesFileToken(t *testing.T) {
	t.Setenv("DISCORD_TOKEN", "override-token")
	t.Setenv("DISCORD_ERROR_CHANNEL_IDS", "")

	cfgPath := filepath.Join(t.TempDir(), "bot_config.json")
	if err := os.WriteFile(cfgPath, []byte(`{"ChannelIDsToReportErrorsTo":["999"]}`), 0o600); err != nil {
		t.Fatal(err)
	}

	cfg, err := getConfig(cfgPath)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Token != "override-token" {
		t.Fatalf("got token %q, want %q", cfg.Token, "override-token")
	}
	if len(cfg.ChannelIDsToReportErrorsTo) != 1 || cfg.ChannelIDsToReportErrorsTo[0] != "999" {
		t.Fatalf("expected file channels to be preserved, got: %#v", cfg.ChannelIDsToReportErrorsTo)
	}
}

func TestGetConfigRejectsMissingToken(t *testing.T) {
	t.Setenv("DISCORD_TOKEN", "")
	t.Setenv("DISCORD_ERROR_CHANNEL_IDS", "")

	cfgPath := filepath.Join(t.TempDir(), "bot_config.json")
	if err := os.WriteFile(cfgPath, []byte(`{"ChannelIDsToReportErrorsTo":["999"]}`), 0o600); err != nil {
		t.Fatal(err)
	}

	if _, err := getConfig(cfgPath); err == nil {
		t.Fatalf("expected missing token to fail, but it succeeded")
	}
}

func TestGetConfigLegacyFileOnlyStillWorks(t *testing.T) {
	t.Setenv("DISCORD_TOKEN", "")
	t.Setenv("DISCORD_ERROR_CHANNEL_IDS", "")

	cfgPath := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(cfgPath, []byte(`{"Token":"legacy-token","ChannelIDsToReportErrorsTo":["555"]}`), 0o600); err != nil {
		t.Fatal(err)
	}

	cfg, err := getConfig(cfgPath)
	if err != nil {
		t.Fatalf("expected legacy config.json to succeed, got error: %v", err)
	}
	if cfg.Token != "legacy-token" {
		t.Fatalf("got token %q, want %q", cfg.Token, "legacy-token")
	}
}
