package utils

import (
	"testing"

	"github.com/jmoiron/sqlx"
	_ "modernc.org/sqlite"
)

func TestDefaultIncidentImpact(t *testing.T) {
	db, err := sqlx.Open("sqlite", "file:utils-settings-test?mode=memory&cache=shared")
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer db.Close()
	if _, err := db.Exec(`CREATE TABLE Settings (key TEXT PRIMARY KEY, value TEXT NOT NULL, updated_at TEXT NOT NULL DEFAULT (datetime('now')))`); err != nil {
		t.Fatalf("create settings table: %v", err)
	}
	InitSettingsDB(db)
	WarmupSettings()

	if got := DefaultIncidentImpact(); got != "major" {
		t.Fatalf("missing setting should default to major, got %q", got)
	}
	for _, want := range []string{"minor", "major", "critical"} {
		if err := SetSetting("default_incident_impact", want); err != nil {
			t.Fatalf("set setting: %v", err)
		}
		if got := DefaultIncidentImpact(); got != want {
			t.Fatalf("DefaultIncidentImpact() = %q, want %q", got, want)
		}
	}
	if err := SetSetting("default_incident_impact", "invalid"); err != nil {
		t.Fatalf("set invalid setting: %v", err)
	}
	if got := DefaultIncidentImpact(); got != "major" {
		t.Fatalf("invalid setting should fall back to major, got %q", got)
	}
}
