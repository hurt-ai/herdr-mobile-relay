package push

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"
)

// The phone app's origin and the relay's host as the probes hand them to the manager.
const (
	ntfyProbeOrigin = "https://app.example"
	ntfyProbeHost   = "probe-host"
	ntfyProbeTopic  = "probe-topic"
	ntfyProbePane   = "w3:pB5"
)

// ntfyMessage is one publication as the stand-in ntfy server received it.
type ntfyMessage struct {
	Path    string
	Topic   string `json:"topic"`
	Title   string `json:"title"`
	Message string `json:"message"`
	Click   string `json:"click"`
}

// ntfyStandIn answers every publication with the next status in replies (the last one repeats).
type ntfyStandIn struct {
	server  *httptest.Server
	mu      sync.Mutex
	got     []ntfyMessage
	replies []int
}

func newNTFYStandIn(t *testing.T, replies ...int) *ntfyStandIn {
	t.Helper()
	if len(replies) == 0 {
		replies = []int{http.StatusOK}
	}
	stand := &ntfyStandIn{replies: replies}
	stand.server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		var message ntfyMessage
		_ = json.Unmarshal(body, &message)
		message.Path = r.URL.Path
		stand.mu.Lock()
		stand.got = append(stand.got, message)
		status := stand.replies[0]
		if len(stand.replies) > 1 {
			stand.replies = stand.replies[1:]
		}
		stand.mu.Unlock()
		w.WriteHeader(status)
	}))
	t.Cleanup(stand.server.Close)
	return stand
}

func (s *ntfyStandIn) messages() []ntfyMessage {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]ntfyMessage(nil), s.got...)
}

// policyWith is the default policy of deviceID with the delivery fields laid over it, as the app
// sends them over push_policy_set.
func policyWith(t *testing.T, deviceID string, fields map[string]any) DevicePolicy {
	t.Helper()
	base := DefaultDevicePolicy(deviceID, "en")
	base.Settle = 0
	base.Cooldown = 0
	raw, err := json.Marshal(base)
	if err != nil {
		t.Fatal(err)
	}
	var merged map[string]any
	if err := json.Unmarshal(raw, &merged); err != nil {
		t.Fatal(err)
	}
	for name, value := range fields {
		merged[name] = value
	}
	raw, err = json.Marshal(merged)
	if err != nil {
		t.Fatal(err)
	}
	var policy DevicePolicy
	if err := json.Unmarshal(raw, &policy); err != nil {
		t.Fatal(err)
	}
	return policy
}

// tellLinkTarget hands the manager the app's origin and the relay's host, which a click needs.
func tellLinkTarget(t *testing.T, manager *Manager) {
	t.Helper()
	target, ok := any(manager).(interface{ SetLinkTarget(appOrigin, host string) })
	if !ok {
		t.Log("the manager cannot be told the app origin and the relay host a click must open")
		return
	}
	target.SetLinkTarget(ntfyProbeOrigin, ntfyProbeHost)
}

type ntfyStand struct {
	manager  *Manager
	ntfy     *ntfyStandIn
	webPush  int
	now      time.Time
	deviceID string
}

// newNTFYStand is a manager with device-1 delivering to the stand-in ntfy; withSubscription also
// gives the device a browser subscription, so a web-push that must not leave has somewhere to go.
func newNTFYStand(t *testing.T, withSubscription bool, replies ...int) *ntfyStand {
	t.Helper()
	manager, err := NewManager(t.TempDir(), testLogger())
	if err != nil {
		t.Fatal(err)
	}
	stand := &ntfyStand{manager: manager, ntfy: newNTFYStandIn(t, replies...), deviceID: "device-1",
		now: time.Date(2026, time.November, 16, 18, 0, 0, 0, time.UTC)}
	if withSubscription {
		if err := manager.Subscribe(typedTestSubscription(stand.deviceID, "https://fcm.googleapis.com/one")); err != nil {
			t.Fatal(err)
		}
	}
	manager.sendPush = func(context.Context, Subscription, []byte, sendOptions) error {
		stand.webPush++
		return nil
	}
	policy := policyWith(t, stand.deviceID, map[string]any{
		"delivery": "ntfy", "ntfy_url": stand.ntfy.server.URL, "ntfy_topic": ntfyProbeTopic,
	})
	if err := manager.SetPolicy(policy); err != nil {
		t.Fatalf("SetPolicy(ntfy) = %v", err)
	}
	tellLinkTarget(t, manager)
	return stand
}

func headKey(deviceID string) PushEventKey {
	key := typedTestKey(deviceID)
	key.PaneID = ntfyProbePane
	return key
}

func (s *ntfyStand) publish(t *testing.T, key PushEventKey, title, body string) {
	t.Helper()
	published, err := s.manager.Publish(t.Context(), PublishRequest{
		Key: key, Preview: PreviewQuestion, Title: title, Body: body,
		CreatedAt: s.now, ExpiresAt: s.now.Add(time.Hour),
	})
	if err != nil || published.Queued != 1 {
		t.Fatalf("Publish() = %#v, %v", published, err)
	}
}

func (s *ntfyStand) run(t *testing.T, at time.Time) []DeliveryResult {
	t.Helper()
	results, err := runAt(t.Context(), s.manager, at)
	if err != nil {
		t.Fatal(err)
	}
	return results
}

// notifyTarget decodes the #notify= target of a click on the app origin, or fails.
func notifyTarget(t *testing.T, click string) map[string]any {
	t.Helper()
	prefix := ntfyProbeOrigin + "/#notify="
	if !strings.HasPrefix(click, prefix) {
		t.Fatalf("click = %q, want %s<target>", click, prefix)
	}
	raw, err := url.QueryUnescape(strings.TrimPrefix(click, prefix))
	if err != nil {
		t.Fatalf("click target does not unescape: %v", err)
	}
	var target map[string]any
	if err := json.Unmarshal([]byte(raw), &target); err != nil {
		t.Fatalf("click target %q is not JSON: %v", raw, err)
	}
	return target
}

func TestAHeadEventGoesToNTFYAndNotToTheBrowser(t *testing.T) {
	stand := newNTFYStand(t, true)
	stand.publish(t, headKey(stand.deviceID), "agent needs approval", "git push origin main")
	stand.run(t, stand.now)

	got := stand.ntfy.messages()
	if len(got) != 1 {
		t.Fatalf("ntfy received %d publications, want 1", len(got))
	}
	message := got[0]
	if message.Topic != ntfyProbeTopic || message.Title != "agent needs approval" ||
		message.Message != "git push origin main" {
		t.Errorf("ntfy publication = %+v, want topic %q with the web-push title and body", message, ntfyProbeTopic)
	}
	target := notifyTarget(t, message.Click)
	if target["pane_id"] != ntfyProbePane || target["host"] != ntfyProbeHost {
		t.Errorf("click opens %v, want pane %q on host %q", target, ntfyProbePane, ntfyProbeHost)
	}
	if stand.webPush != 0 {
		t.Errorf("web-push sent %d times to a device that chose ntfy", stand.webPush)
	}
}

func TestADeviceWithoutABrowserSubscriptionStillHearsThroughNTFY(t *testing.T) {
	stand := newNTFYStand(t, false)
	published, err := stand.manager.Publish(t.Context(), PublishRequest{
		Key: headKey(""), Preview: PreviewQuestion, Title: "agent needs approval", Body: "rm -rf build",
		CreatedAt: stand.now, ExpiresAt: stand.now.Add(time.Hour),
	})
	if err != nil {
		t.Fatal(err)
	}
	if published.Queued != 1 {
		t.Fatalf("Publish() queued %d for an ntfy-only device, want 1", published.Queued)
	}
	stand.run(t, stand.now)
	if got := stand.ntfy.messages(); len(got) != 1 {
		t.Fatalf("ntfy received %d publications, want 1", len(got))
	}
}

func TestABrowserDeviceKeepsWebPushAndNTFYHearsNothing(t *testing.T) {
	manager, err := NewManager(t.TempDir(), testLogger())
	if err != nil {
		t.Fatal(err)
	}
	ntfy := newNTFYStandIn(t)
	if err := manager.Subscribe(typedTestSubscription("device-1", "https://fcm.googleapis.com/one")); err != nil {
		t.Fatal(err)
	}
	webPush := 0
	manager.sendPush = func(context.Context, Subscription, []byte, sendOptions) error {
		webPush++
		return nil
	}
	policy := policyWith(t, "device-1", map[string]any{
		"delivery": "browser", "ntfy_url": ntfy.server.URL, "ntfy_topic": ntfyProbeTopic,
	})
	if err := manager.SetPolicy(policy); err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, time.November, 16, 18, 0, 0, 0, time.UTC)
	if _, err := manager.Publish(t.Context(), PublishRequest{
		Key: headKey(""), Preview: PreviewQuestion, Title: "t", Body: "b",
		CreatedAt: now, ExpiresAt: now.Add(time.Hour),
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := runAt(t.Context(), manager, now); err != nil {
		t.Fatal(err)
	}
	if webPush != 1 {
		t.Errorf("web-push sent %d times, want 1", webPush)
	}
	if got := ntfy.messages(); len(got) != 0 {
		t.Errorf("ntfy received %d publications from a browser device", len(got))
	}
}

func TestNTFYDeliveryWithoutAddressOrTopicIsRefused(t *testing.T) {
	manager, err := NewManager(t.TempDir(), testLogger())
	if err != nil {
		t.Fatal(err)
	}
	cases := map[string]map[string]any{
		"no address": {"delivery": "ntfy", "ntfy_topic": ntfyProbeTopic},
		"no topic":   {"delivery": "ntfy", "ntfy_url": "https://ntfy.example"},
		"blank both": {"delivery": "ntfy", "ntfy_url": " ", "ntfy_topic": ""},
	}
	for name, fields := range cases {
		t.Run(name, func(t *testing.T) {
			if err := manager.SetPolicy(policyWith(t, "device-1", fields)); err == nil {
				t.Fatal("SetPolicy accepted ntfy delivery it cannot deliver")
			}
			if stored := manager.Policy("device-1", "en"); policyDelivery(t, stored) == "ntfy" {
				t.Errorf("a refused policy was stored: %+v", stored)
			}
		})
	}
}

// policyDelivery is the delivery a stored policy carries, read through its JSON form.
func policyDelivery(t *testing.T, policy DevicePolicy) string {
	t.Helper()
	raw, err := json.Marshal(policy)
	if err != nil {
		t.Fatal(err)
	}
	var fields map[string]any
	if err := json.Unmarshal(raw, &fields); err != nil {
		t.Fatal(err)
	}
	delivery, _ := fields["delivery"].(string)
	return delivery
}

func TestAnUnreachableNTFYKeepsTheEventQueuedAndRetries(t *testing.T) {
	stand := newNTFYStand(t, true, http.StatusServiceUnavailable, http.StatusOK)
	stand.publish(t, headKey(stand.deviceID), "agent needs approval", "make deploy")

	first := stand.run(t, stand.now)
	if len(first) != 1 || first[0].Disposition != DeliveryRetrying {
		t.Fatalf("first pass = %#v, want one delivery queued for retry", first)
	}
	if !stand.manager.queue.hasEntriesFor(first[0].Key) {
		t.Fatal("the event left the queue after ntfy refused it")
	}
	second := stand.run(t, first[0].NextAttempt)
	if len(second) != 1 || second[0].Disposition != DeliveryAccepted {
		t.Fatalf("retry pass = %#v, want the delivery accepted", second)
	}
	if got := stand.ntfy.messages(); len(got) != 2 {
		t.Errorf("ntfy received %d publications, want 2 (refused, then retried)", len(got))
	}
}

func TestAGeneralEventOpensTheAppRoot(t *testing.T) {
	for _, category := range []Category{CategoryUpdate, CategoryTest, CategoryParticipation} {
		t.Run(string(category), func(t *testing.T) {
			stand := newNTFYStand(t, true)
			key := PushEventKey{DeviceID: stand.deviceID, EventID: "event-" + string(category), Category: category}
			stand.publish(t, key, "outside", "an event without a pane")
			stand.run(t, stand.now)
			got := stand.ntfy.messages()
			if len(got) != 1 {
				t.Fatalf("ntfy received %d publications, want 1", len(got))
			}
			if got[0].Click != ntfyProbeOrigin+"/" {
				t.Errorf("click = %q, want the app root %q", got[0].Click, ntfyProbeOrigin+"/")
			}
		})
	}
}

func TestAnNTFYRefusalDoesNotPruneTheBrowserSubscription(t *testing.T) {
	for _, status := range []int{http.StatusNotFound, http.StatusGone} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			stand := newNTFYStand(t, true, status)
			stand.publish(t, headKey(stand.deviceID), "agent needs approval", "make deploy")
			results := stand.run(t, stand.now)
			if got := stand.ntfy.messages(); len(got) != 1 {
				t.Fatalf("ntfy received %d publications, want 1", len(got))
			}
			if len(results) != 1 || results[0].Disposition == DeliveryPruned {
				t.Errorf("an ntfy %d was read as a dead browser subscription: %#v", status, results)
			}
			kept := false
			for _, sub := range stand.manager.Subscriptions() {
				kept = kept || sub.DeviceID == stand.deviceID
			}
			if !kept {
				t.Errorf("an ntfy %d removed the device's browser subscription", status)
			}
		})
	}
}
