package app

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/0cv/herdr-mobile-relay/internal/config"
	"github.com/0cv/herdr-mobile-relay/internal/push"
)

func humanPushTestLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelError}))
}

// newHumanPushServer builds a Server carrying only what the participation entry needs: a push
// manager with one subscribed device and a token. It returns the handler.
func newHumanPushServer(t *testing.T, token string) http.HandlerFunc {
	t.Helper()
	manager, err := push.NewManager(t.TempDir(), humanPushTestLogger())
	if err != nil {
		t.Fatal(err)
	}
	var sub push.Subscription
	sub.DeviceID = "device-1"
	sub.Endpoint = "https://fcm.googleapis.com/one"
	sub.Keys.P256dh = "p256dh"
	sub.Keys.Auth = "auth"
	sub.Locale = "en"
	if err := manager.Subscribe(sub); err != nil {
		t.Fatal(err)
	}
	policy := push.DefaultDevicePolicy("device-1", "en")
	policy.Settle = 0
	policy.Cooldown = 0
	if err := manager.SetPolicy(policy); err != nil {
		t.Fatal(err)
	}
	s := &Server{cfg: &config.Config{Token: token}, pushM: manager, logger: humanPushTestLogger()}
	return s.handleHumanParticipation
}

func postHuman(t *testing.T, h http.HandlerFunc, token, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/human/participation", strings.NewReader(body))
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	h(rec, req)
	return rec
}

// A valid question reaches the queue: the key validated as a participation category and the
// default policy delivered it to the one subscribed device.
func TestHumanParticipationDeliversQuestion(t *testing.T) {
	h := newHumanPushServer(t, "0123456789abcdef0123456789abcdef")
	rec := postHuman(t, h, "0123456789abcdef0123456789abcdef",
		`{"class":"question","head":"team/agent","action":"deploy today?","event_id":"261116-1039"}`)
	if rec.Code != http.StatusAccepted {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	var out struct {
		Queued int `json:"queued"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	if out.Queued != 1 {
		t.Fatalf("queued = %d, want 1", out.Queued)
	}
}

func TestHumanParticipationRejectsBadToken(t *testing.T) {
	h := newHumanPushServer(t, "0123456789abcdef0123456789abcdef")
	rec := postHuman(t, h, "wrong-token-00000000000000000000", `{"class":"question","head":"a/b","action":"x","event_id":"e"}`)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", rec.Code)
	}
}

func TestHumanParticipationMissingTokenRejectedWhenConfigured(t *testing.T) {
	h := newHumanPushServer(t, "0123456789abcdef0123456789abcdef")
	rec := postHuman(t, h, "", `{"class":"question","head":"a/b","action":"x","event_id":"e"}`)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", rec.Code)
	}
}

// With no token configured (loopback development) the entry is open, matching config.validate,
// which allows a tokenless relay only on loopback.
func TestHumanParticipationLoopbackAllowsNoToken(t *testing.T) {
	h := newHumanPushServer(t, "")
	rec := postHuman(t, h, "", `{"class":"refusal","head":"a/b","action":"rm -rf …","event_id":"e2"}`)
	if rec.Code != http.StatusAccepted {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
}

func TestHumanParticipationRejectsUnknownClass(t *testing.T) {
	h := newHumanPushServer(t, "")
	rec := postHuman(t, h, "", `{"class":"banana","head":"a/b","action":"x","event_id":"e"}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rec.Code)
	}
}

func TestHumanParticipationRequiresEventID(t *testing.T) {
	h := newHumanPushServer(t, "")
	rec := postHuman(t, h, "", `{"class":"question","head":"a/b","action":"x","event_id":""}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rec.Code)
	}
}

func TestHumanParticipationRequiresHead(t *testing.T) {
	h := newHumanPushServer(t, "")
	rec := postHuman(t, h, "", `{"class":"question","head":"","action":"x","event_id":"e"}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rec.Code)
	}
}
