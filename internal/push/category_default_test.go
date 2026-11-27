package push

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// A category the saved policy does not name takes its default rather than reading as switched off:
// a policy saved by an app that did not yet know a category must not silence it.

func participationKey() PushEventKey {
	return PushEventKey{EventID: "261117-0900", Category: CategoryParticipation}
}

func publishParticipation(t *testing.T, manager *Manager) PublishResult {
	t.Helper()
	now := time.Date(2026, time.November, 17, 9, 0, 0, 0, time.UTC)
	result, err := manager.Publish(t.Context(), PublishRequest{
		Key: participationKey(), Title: "worker needs you", Body: "question",
		CreatedAt: now, ExpiresAt: now.Add(5 * time.Minute),
	})
	if err != nil {
		t.Fatal(err)
	}
	return result
}

func subscribedManager(t *testing.T, dir string) *Manager {
	t.Helper()
	manager, err := NewManager(dir, testLogger())
	if err != nil {
		t.Fatal(err)
	}
	if err := manager.Subscribe(typedTestSubscription("device-1", "https://fcm.googleapis.com/one")); err != nil {
		t.Fatal(err)
	}
	manager.sendPush = func(context.Context, Subscription, []byte, sendOptions) error { return nil }
	return manager
}

// categoriesWithout is the default switch set of a device with `missing` left out, as an older app saved it.
func categoriesWithout(missing Category) map[Category]bool {
	categories := DefaultDevicePolicy("device-1", "en").Categories
	delete(categories, missing)
	return categories
}

func TestAPolicyStoredWithoutParticipationStillDeliversIt(t *testing.T) {
	dir := t.TempDir()
	stored := DefaultDevicePolicy("device-1", "en")
	stored.Categories = categoriesWithout(CategoryParticipation)
	data, err := json.Marshal(policyFile{Policies: map[string]DevicePolicy{"device-1": stored}})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "policies.json"), data, 0o600); err != nil {
		t.Fatal(err)
	}
	manager := subscribedManager(t, dir)

	if result := publishParticipation(t, manager); result.Queued != 1 {
		t.Fatalf("an old policy silenced the farm event: %#v", result)
	}
	if !manager.Policy("device-1", "en").Categories[CategoryParticipation] {
		t.Error("the policy shown to the app reads participation as off")
	}
}

func TestAPolicySavedWithoutParticipationStillDeliversIt(t *testing.T) {
	manager := subscribedManager(t, t.TempDir())
	policy := DefaultDevicePolicy("device-1", "en")
	policy.Categories = categoriesWithout(CategoryParticipation)
	if err := manager.SetPolicy(policy); err != nil {
		t.Fatal(err)
	}
	if result := publishParticipation(t, manager); result.Queued != 1 {
		t.Fatalf("a saved policy without participation silenced it: %#v", result)
	}
}

func TestParticipationSwitchedOffStaysOff(t *testing.T) {
	manager := subscribedManager(t, t.TempDir())
	policy := DefaultDevicePolicy("device-1", "en")
	policy.Categories[CategoryParticipation] = false
	if err := manager.SetPolicy(policy); err != nil {
		t.Fatal(err)
	}
	if result := publishParticipation(t, manager); result.Queued != 0 || result.Suppressed != 1 {
		t.Fatalf("a device that switched participation off still got it: %#v", result)
	}
}
