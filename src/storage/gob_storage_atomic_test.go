package storage

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BKrajancic/boby/m/v2/src/service"
)

func TestGobLoadFromFileAtomicPersistence(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "storage.gob")

	gs, err := LoadFromFile(path)
	if err != nil {
		t.Fatalf("LoadFromFile (create) failed: %v", err)
	}

	guild := service.Guild{ServiceID: "Discord", GuildID: "123"}
	if err := gs.SetGuildValue(guild, "prefix", "?"); err != nil {
		t.Fatalf("SetGuildValue failed: %v", err)
	}
	if err := gs.SetAdmin(guild, "admin1"); err != nil {
		t.Fatalf("SetAdmin failed: %v", err)
	}
	if err := gs.SetAdmin(guild, "admin1"); err != nil {
		t.Fatalf("duplicate SetAdmin failed: %v", err)
	}

	reloaded, err := LoadFromFile(path)
	if err != nil {
		t.Fatalf("LoadFromFile (reload) failed: %v", err)
	}
	val, ok := reloaded.GetGuildValue(guild, "prefix")
	if !ok || val != "?" {
		t.Fatalf("expected prefix '?', got %v (ok=%v)", val, ok)
	}
	if !reloaded.IsAdmin(guild, "admin1") {
		t.Fatalf("expected admin1 to be admin after reload")
	}

	adminsVal, _ := reloaded.GetGuildValue(guild, AdminKey)
	if admins, ok := adminsVal.([]string); !ok || len(admins) != 1 {
		t.Fatalf("expected deduplicated admins slice of len 1, got %#v", adminsVal)
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("ReadDir failed: %v", err)
	}
	for _, entry := range entries {
		if strings.HasSuffix(entry.Name(), ".tmp") {
			t.Fatalf("found leftover temp file: %s", entry.Name())
		}
	}
}
