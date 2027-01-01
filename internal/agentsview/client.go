package agentsview

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"
)

type Session struct {
	ID               string `json:"id"`
	Project          string `json:"project"`
	Machine          string `json:"machine,omitempty"`
	Agent            string `json:"agent"`
	FirstMessage     string `json:"first_message,omitempty"`
	DisplayName      string `json:"display_name,omitempty"`
	StartedAt        string `json:"started_at,omitempty"`
	EndedAt          string `json:"ended_at,omitempty"`
	MessageCount     int    `json:"message_count"`
	ParentSessionID  string `json:"parent_session_id,omitempty"`
	RelationshipType string `json:"relationship_type,omitempty"`
	CWD              string `json:"cwd,omitempty"`
	DeletedAt        string `json:"deleted_at,omitempty"`
}

type Continuation struct {
	SessionID         string `json:"session_id"`
	PreviousSessionID string `json:"previous_session_id"`
	CreatedAt         string `json:"created_at,omitempty"`
	UpdatedAt         string `json:"updated_at,omitempty"`
}

type APIError struct {
	StatusCode int
	Message    string
}

func (e *APIError) Error() string {
	if e.Message != "" {
		return fmt.Sprintf("agentsview HTTP %d: %s", e.StatusCode, e.Message)
	}
	return fmt.Sprintf("agentsview HTTP %d", e.StatusCode)
}

func (e *APIError) IsNotFound() bool {
	return e.StatusCode == http.StatusNotFound
}

func (e *APIError) IsBadRequest() bool {
	return e.StatusCode == http.StatusBadRequest
}

func IsNotFound(err error) bool {
	var apiErr *APIError
	return errors.As(err, &apiErr) && apiErr.IsNotFound()
}

func IsBadRequest(err error) bool {
	var apiErr *APIError
	return errors.As(err, &apiErr) && apiErr.IsBadRequest()
}

type Client interface {
	GetSessionsByIDs(ctx context.Context, ids []string) ([]Session, error)
	GetSession(ctx context.Context, id string) (*Session, error)
	GetContinuations(ctx context.Context) ([]Continuation, error)
	PutContinuation(ctx context.Context, sessionID, previousSessionID string) error
	DeleteContinuation(ctx context.Context, sessionID string) error
	InvalidateCache()
}

type HTTPClient struct {
	baseURL    string
	token      string
	httpClient *http.Client

	mu                 sync.RWMutex
	cacheTTL           time.Duration
	sessionsCache      map[string]cachedSession
	continuationsCache *cachedContinuations
}

type cachedSession struct {
	sess      Session
	expiresAt time.Time
}

type cachedContinuations struct {
	items     []Continuation
	expiresAt time.Time
}

func NewClient(baseURL, token string) *HTTPClient {
	return &HTTPClient{
		baseURL: strings.TrimRight(baseURL, "/"),
		token:   token,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
		cacheTTL:      5 * time.Second,
		sessionsCache: make(map[string]cachedSession),
	}
}

func (c *HTTPClient) SetCacheTTL(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.cacheTTL = d
	if d <= 0 {
		c.sessionsCache = make(map[string]cachedSession)
		c.continuationsCache = nil
	}
}

func (c *HTTPClient) InvalidateCache() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.sessionsCache = make(map[string]cachedSession)
	c.continuationsCache = nil
}
