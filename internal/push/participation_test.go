package push

import (
	"context"
	"encoding/json"
	"testing"
	"time"
)

// A participation event from outside herdr carries its own title/body (head + action), needs no pane
// target, is delivered to every subscribed device, and is NOT retracted by the herdr-inventory
// reconcile — it is fire-and-forget, like update and test.
func TestParticipationPushDeliversCustomTextAndSurvivesReconcile(t *testing.T) {
	manager, err := NewManager(t.TempDir(), testLogger())
	if err != nil {
		t.Fatal(err)
	}
	if err := manager.Subscribe(typedTestSubscription("device-1", "https://fcm.googleapis.com/one")); err != nil {
		t.Fatal(err)
	}
	policy := DefaultDevicePolicy("device-1", "en")
	policy.Settle = 0
	policy.Cooldown = 0
	if err := manager.SetPolicy(policy); err != nil {
		t.Fatal(err)
	}
	var sent []Payload
	manager.sendPush = func(_ context.Context, _ Subscription, payload []byte, _ sendOptions) error {
		var typed Payload
		if err := json.Unmarshal(payload, &typed); err != nil {
			return err
		}
		sent = append(sent, typed)
		return nil
	}
	now := time.Date(2026, time.November, 16, 12, 0, 0, 0, time.UTC)
	// No pane/terminal/generation: a participation event does not know the relay's herdr target.
	key := PushEventKey{EventID: "261116-1039", Category: CategoryParticipation}
	published, err := manager.Publish(t.Context(), PublishRequest{
		Key: key, Title: "team/agent needs you", Body: "question · deploy today?",
		CreatedAt: now, ExpiresAt: now.Add(5 * time.Minute),
	})
	if err != nil || published.Queued != 1 {
		t.Fatalf("Publish() = %#v, %v", published, err)
	}
	if _, err := runAt(t.Context(), manager, now); err != nil {
		t.Fatal(err)
	}
	if len(sent) != 1 {
		t.Fatalf("delivered %d payloads, want 1", len(sent))
	}
	if sent[0].Category != CategoryParticipation {
		t.Errorf("category = %q, want participation", sent[0].Category)
	}
	if sent[0].Title != "team/agent needs you" || sent[0].Body != "question · deploy today?" {
		t.Errorf("title/body = %q / %q", sent[0].Title, sent[0].Body)
	}

	// Reconcile against an EMPTY herdr inventory must leave the participation event alone: it is
	// not derived from agent state. A retraction would enqueue a retract payload delivered next.
	sent = nil
	if err := manager.Reconcile(t.Context(), func(PushEventKey) bool { return false }); err != nil {
		t.Fatal(err)
	}
	if _, err := runAt(t.Context(), manager, now.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	if len(sent) != 0 {
		t.Fatalf("reconcile retracted the participation push: %d sends", len(sent))
	}
}

// The default device policy delivers participation, so a participation push reaches a phone that never
// touched the (later-stage) category switcher.
func TestParticipationEnabledInDefaultPolicy(t *testing.T) {
	policy := DefaultDevicePolicy("device-1", "en")
	if !policy.Categories[CategoryParticipation] {
		t.Fatal("participation is off in the default policy")
	}
}

// A participation event names the head's pane so a tap opens it, but the head's own state changes must not
// take it back: the human still has to answer the question, whatever the pane does meanwhile.
func TestAParticipationEventWithAPaneSurvivesThePanesStateChange(t *testing.T) {
	manager, err := NewManager(t.TempDir(), testLogger())
	if err != nil {
		t.Fatal(err)
	}
	if err := manager.Subscribe(typedTestSubscription("device-1", "https://fcm.googleapis.com/one")); err != nil {
		t.Fatal(err)
	}
	policy := DefaultDevicePolicy("device-1", "en")
	policy.Settle = time.Minute
	policy.Cooldown = 0
	if err := manager.SetPolicy(policy); err != nil {
		t.Fatal(err)
	}
	var sent []Payload
	manager.sendPush = func(_ context.Context, _ Subscription, payload []byte, _ sendOptions) error {
		var typed Payload
		if err := json.Unmarshal(payload, &typed); err != nil {
			return err
		}
		sent = append(sent, typed)
		return nil
	}
	now := time.Date(2026, time.November, 17, 7, 0, 0, 0, time.UTC)
	key := PushEventKey{EventID: "261117-0700", PaneID: "w3:pB5", Category: CategoryParticipation}
	if published, err := manager.Publish(t.Context(), PublishRequest{
		Key: key, Title: "team/agent needs you", Body: "question", CreatedAt: now, ExpiresAt: now.Add(time.Hour),
	}); err != nil || published.Queued != 1 {
		t.Fatalf("Publish() = %#v, %v", published, err)
	}
	retirePane(t, manager, "w3:pB5")
	if false {
		t.Fatal(err)
	}
	if _, err := runAt(t.Context(), manager, now.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	if len(sent) != 1 || sent[0].Retract {
		t.Fatalf("the pane's state change took the participation event back: sent %#v", sent)
	}
}
