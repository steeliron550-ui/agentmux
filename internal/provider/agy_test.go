package provider

import (
	"database/sql"
	"path/filepath"
	"testing"

	_ "modernc.org/sqlite"
)

func TestResolveAGYTitleFromSummariesDB(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "conversation_summaries.db")
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.Exec(`
PRAGMA journal_mode=WAL;
CREATE TABLE conversation_summaries (conversation_id TEXT PRIMARY KEY, title TEXT NOT NULL DEFAULT '', preview TEXT NOT NULL DEFAULT '');
INSERT INTO conversation_summaries (conversation_id, title, preview) VALUES ('cid-1', 'Summary Title', 'Preview text');
INSERT INTO conversation_summaries (conversation_id, title, preview) VALUES ('cid-2', '', 'Fallback Preview');
`)
	if err != nil {
		t.Fatal(err)
	}
	db.Close()

	if got := ResolveAGYTitle(dir, "cid-1"); got != "Summary Title" {
		t.Errorf("ResolveAGYTitle(cid-1) = %q, want Summary Title", got)
	}
	if got := ResolveAGYTitle(dir, "cid-2"); got != "Fallback Preview" {
		t.Errorf("ResolveAGYTitle(cid-2) = %q, want Fallback Preview", got)
	}
}
