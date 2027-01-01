package agentsview

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestGetSessionsByIDsChunkingAndAuth(t *testing.T) {
	var requests []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer test-token" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		requests = append(requests, r.URL.RawQuery)
		if r.URL.Query().Get("limit") != "100" || r.URL.Query().Get("include_children") != "true" {
			t.Errorf("missing limit=100 or include_children=true in %q", r.URL.RawQuery)
		}
		ids := strings.Split(r.URL.Query().Get("ids"), ",")
		var out []Session
		for _, id := range ids {
			out = append(out, Session{ID: id, Agent: "antigravity-cli", DisplayName: "title-" + id})
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"sessions": out})
	}))
	defer srv.Close()

	client := NewClient(srv.URL, "test-token")
	client.SetCacheTTL(0)

	var ids []string
	for i := 0; i < 150; i++ {
		ids = append(ids, fmt.Sprintf("antigravity-cli:%03d", i))
	}

	sessions, err := client.GetSessionsByIDs(context.Background(), ids)
	if err != nil {
		t.Fatalf("GetSessionsByIDs error = %v", err)
	}
	if len(sessions) != 150 {
		t.Fatalf("len(sessions) = %d, want 150", len(sessions))
	}
	if len(requests) != 2 {
		t.Fatalf("expected 2 chunked requests for 150 IDs, got %d", len(requests))
	}
}
