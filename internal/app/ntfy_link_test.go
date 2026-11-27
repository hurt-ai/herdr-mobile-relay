package app

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/0cv/herdr-mobile-relay/internal/config"
	"github.com/0cv/herdr-mobile-relay/internal/push"
)

// ntfyLinkStand is a server whose one device hears through a stand-in ntfy; clicks() are the
// click links of what ntfy received.
type ntfyLinkStand struct {
	server *Server
	mu     sync.Mutex
	got    []string
}

func newNTFYLinkStand(t *testing.T) *ntfyLinkStand {
	t.Helper()
	stand := &ntfyLinkStand{}
	ntfy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		var message struct {
			Click string `json:"click"`
		}
		_ = json.Unmarshal(body, &message)
		stand.mu.Lock()
		stand.got = append(stand.got, message.Click)
		stand.mu.Unlock()
	}))
	t.Cleanup(ntfy.Close)
	manager, err := push.NewManager(t.TempDir(), humanPushTestLogger())
	if err != nil {
		t.Fatal(err)
	}
	policy := push.DefaultDevicePolicy("device-1", "en")
	policy.Settle, policy.Cooldown = 0, 0
	policy.Delivery, policy.NTFYURL, policy.NTFYTopic = push.DeliveryNTFY, ntfy.URL, "probe-topic"
	if err := manager.SetPolicy(policy); err != nil {
		t.Fatal(err)
	}
	stand.server = &Server{
		cfg:      &config.Config{RuntimeDir: t.TempDir()},
		pushM:    manager,
		logger:   humanPushTestLogger(),
		hostname: "probe-host",
	}
	return stand
}

// clickOfAHeadEvent publishes one head event and returns the click ntfy received for it.
func (s *ntfyLinkStand) clickOfAHeadEvent(t *testing.T) string {
	t.Helper()
	now := time.Now().UTC()
	key := push.PushEventKey{ServerSessionID: "primary", PaneID: "w3:pB5", TerminalID: "terminal-1",
		EventID: "event-1", InteractionRevision: 1, Category: push.CategoryQuestion}
	if _, err := s.server.pushM.Publish(t.Context(), push.PublishRequest{
		Key: key, Preview: push.PreviewQuestion, Title: "t", Body: "b", CreatedAt: now, ExpiresAt: now.Add(time.Hour),
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.server.pushM.RunOnce(t.Context()); err != nil {
		t.Fatal(err)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.got) != 1 {
		t.Fatalf("ntfy received %d publications, want 1", len(s.got))
	}
	return s.got[0]
}

func assertClickOpensPaneOn(t *testing.T, click, origin, host string) {
	t.Helper()
	prefix := origin + "/#notify="
	if !strings.HasPrefix(click, prefix) {
		t.Fatalf("click = %q, want %s<target>", click, prefix)
	}
	raw, err := url.QueryUnescape(strings.TrimPrefix(click, prefix))
	if err != nil {
		t.Fatal(err)
	}
	var target map[string]any
	if err := json.Unmarshal([]byte(raw), &target); err != nil {
		t.Fatal(err)
	}
	if target["pane_id"] != "w3:pB5" || target["host"] != host {
		t.Errorf("click opens %v, want pane w3:pB5 on host %q", target, host)
	}
}

func TestARegisteredAppOriginReachesTheNTFYClick(t *testing.T) {
	stand := newNTFYLinkStand(t)
	if err := stand.server.storePhoneAppOrigin("https://app.example"); err != nil {
		t.Fatal(err)
	}
	assertClickOpensPaneOn(t, stand.clickOfAHeadEvent(t), "https://app.example", "probe-host")
}

func TestARelayStartedWithARecordedOriginHandsItToPush(t *testing.T) {
	stand := newNTFYLinkStand(t)
	path := filepath.Join(stand.server.cfg.RuntimeDir, "phone-app-origin")
	if err := os.WriteFile(path, []byte("https://recorded.example\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	link, ok := any(stand.server).(interface{ linkPushToApp() })
	if !ok {
		t.Fatal("the server has no step that hands the recorded app origin to push")
	}
	link.linkPushToApp()
	assertClickOpensPaneOn(t, stand.clickOfAHeadEvent(t), "https://recorded.example", "probe-host")
}

func TestTheAppChoosesNTFYDeliveryOverTheWire(t *testing.T) {
	current := push.DefaultDevicePolicy("device-1", "en")
	raw := json.RawMessage(`{"categories":{"question":true},"settle_ms":0,"cooldown_ms":0,` +
		`"delivery":"ntfy","ntfy_url":"https://ntfy.example","ntfy_topic":"probe-topic"}`)
	policy, err := boundPushPolicy(raw, "device-1", "en", current)
	if err != nil {
		t.Fatal(err)
	}
	if policy.Delivery != push.DeliveryNTFY || policy.NTFYURL != "https://ntfy.example" || policy.NTFYTopic != "probe-topic" {
		t.Errorf("bound policy = %+v, want ntfy delivery with its address and topic", policy)
	}
	response := pushPolicyResponse(policy)
	if response["delivery"] != push.DeliveryNTFY || response["ntfy_url"] != "https://ntfy.example" ||
		response["ntfy_topic"] != "probe-topic" {
		t.Errorf("policy shown to the app = %v, want the delivery it chose", response)
	}
}

func TestAnAppThatDoesNotKnowDeliveryKeepsTheChosenNTFY(t *testing.T) {
	current := push.DefaultDevicePolicy("device-1", "en")
	current.Delivery, current.NTFYURL, current.NTFYTopic = push.DeliveryNTFY, "https://ntfy.example", "probe-topic"
	raw := json.RawMessage(`{"categories":{"question":false},"settle_ms":0,"cooldown_ms":0}`)
	policy, err := boundPushPolicy(raw, "device-1", "en", current)
	if err != nil {
		t.Fatal(err)
	}
	if policy.Delivery != push.DeliveryNTFY || policy.NTFYTopic != "probe-topic" {
		t.Errorf("a policy without delivery fields reset the device to %+v", policy)
	}
}
