package push

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
)

// ntfyEndpointPrefix marks the queue address of a device that hears only through ntfy.
const ntfyEndpointPrefix = "ntfy:"

// SetLinkTarget tells the manager the phone app's origin and this relay's host, which an ntfy click
// needs: the app only opens links on its own origin, and the host picks the pair a pane belongs to.
func (m *Manager) SetLinkTarget(appOrigin, host string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.appOrigin = strings.TrimRight(strings.TrimSpace(appOrigin), "/")
	m.linkHost = strings.TrimSpace(host)
}

func (m *Manager) linkTarget() (string, string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.appOrigin, m.linkHost
}

// deliver sends one queued payload the way its device asked for: ntfy or the browser.
func (m *Manager) deliver(ctx context.Context, sub Subscription, payload []byte, options sendOptions) error {
	policy := m.policy.Get(sub.DeviceID, sub.Locale)
	if policy.DeliversThroughNTFY() {
		return m.sendNTFY(ctx, policy, payload)
	}
	return m.sendPush(ctx, sub, payload, options)
}

// ntfyOnlySubscriptions are queue addresses for ntfy devices that hold no browser subscription.
func (m *Manager) ntfyOnlySubscriptions(have map[string]bool) []Subscription {
	var out []Subscription
	for _, policy := range m.policy.ntfyPolicies() {
		if have[policy.DeviceID] {
			continue
		}
		out = append(out, Subscription{
			Endpoint: ntfyEndpointPrefix + policy.DeviceID,
			DeviceID: policy.DeviceID,
			Locale:   policy.Locale,
			Platform: PlatformOther,
		})
	}
	return out
}

func (p *PolicyEngine) ntfyPolicies() []DevicePolicy {
	p.mu.Lock()
	defer p.mu.Unlock()
	var out []DevicePolicy
	for _, policy := range p.state.Policies {
		if policy.DeliversThroughNTFY() {
			out = append(out, clonePolicy(policy))
		}
	}
	return out
}

type ntfyPublication struct {
	Topic   string `json:"topic"`
	Title   string `json:"title"`
	Message string `json:"message"`
	Click   string `json:"click,omitempty"`
}

// ntfyError is a refusal of the ntfy server; unlike a web-push 404/410 it never means the
// browser subscription is dead.
type ntfyError struct {
	statusCode int
}

func (e *ntfyError) Error() string {
	return fmt.Sprintf("ntfy returned %d", e.statusCode)
}

func (e *ntfyError) retryable() bool {
	return e.statusCode == http.StatusRequestTimeout || e.statusCode == http.StatusTooManyRequests ||
		e.statusCode >= 500
}

func (m *Manager) sendNTFY(ctx context.Context, policy DevicePolicy, payload []byte) error {
	var typed Payload
	if err := json.Unmarshal(payload, &typed); err != nil {
		return err
	}
	if typed.Retract {
		return nil // ntfy cannot take back a notification it has shown
	}
	origin, host := m.linkTarget()
	body, err := json.Marshal(ntfyPublication{
		Topic: policy.NTFYTopic, Title: typed.Title, Message: typed.Body,
		Click: ntfyClick(origin, host, typed.Key),
	})
	if err != nil {
		return err
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, policy.NTFYURL, bytes.NewReader(body))
	if err != nil {
		return err
	}
	request.Header.Set("Content-Type", "application/json")
	response, err := m.httpClient.Do(request)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	if response.StatusCode >= 200 && response.StatusCode < 300 {
		return nil
	}
	m.logger.Warn("ntfy refused a notification", "device", policy.DeviceID, "status", response.StatusCode)
	return &ntfyError{statusCode: response.StatusCode}
}

// ntfyClick opens the head of a pane event and the app root for any other event; without the
// app origin there is nothing the app would open, so the notification goes without a click.
func ntfyClick(origin, host string, key PushEventKey) string {
	if origin == "" {
		return ""
	}
	switch key.Category {
	case CategoryAttention, CategoryQuestion, CategoryBrief, CategoryFinished, CategoryParticipation:
		if key.PaneID != "" {
			return origin + strings.TrimPrefix(notificationURL(host, key.PaneID, key.EventID, "", 0, 0), ".")
		}
	}
	return origin + "/"
}

// notificationURL is the app link that opens a pane's head: the app reads the target out of the hash.
func notificationURL(host, paneID, eventID, action string, index, total int) string {
	target := struct {
		Host           string `json:"host"`
		PaneID         string `json:"pane_id"`
		NotificationID string `json:"notification_id"`
		Action         string `json:"action,omitempty"`
		Index          *int   `json:"index,omitempty"`
		Total          *int   `json:"total,omitempty"`
	}{
		Host:           host,
		PaneID:         paneID,
		NotificationID: eventID,
		Action:         action,
	}
	if action != "" {
		target.Index = &index
		target.Total = &total
	}
	encoded, _ := json.Marshal(target)
	return "./#notify=" + url.QueryEscape(string(encoded))
}
