package app

import (
	"crypto/subtle"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/0cv/herdr-mobile-relay/internal/push"
)

// The participation entry lets a process outside herdr tell the phone that a person is needed: a
// question put to them or a refusal waiting for review. It is the one inbound HTTP path that
// enqueues a push; every other push is driven by agent state inside the relay. The caller
// authenticates with the relay token (HERDR_RELAY_TOKEN).

// participationClasses are the event kinds a caller may deliver; anything else is refused.
var participationClasses = map[string]bool{"question": true, "refusal": true}

// maxParticipationAction caps the short action shown in the notification body, so a caller cannot
// stuff an unbounded text into a push.
const maxParticipationAction = 200

type participationRequest struct {
	Class   string `json:"class"`
	Head    string `json:"head"`
	Action  string `json:"action"`
	EventID string `json:"event_id"`
	// PaneID is the pane of the head on this machine, which a tap on the notification opens; optional.
	PaneID string `json:"pane_id"`
}

func (s *Server) handleHumanParticipation(w http.ResponseWriter, r *http.Request) {
	// A tokenless relay is a loopback development relay (config.validate refuses a tokenless bind
	// to a non-loopback host); there is nothing to check against, so the door is open locally.
	if s.cfg.Token != "" {
		got := bearerToken(r.Header.Get("Authorization"))
		if subtle.ConstantTimeCompare([]byte(got), []byte(s.cfg.Token)) != 1 {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
	}
	if s.pushM == nil {
		http.Error(w, "push unavailable", http.StatusServiceUnavailable)
		return
	}
	var request participationRequest
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8*1024))
	if err := decoder.Decode(&request); err != nil {
		http.Error(w, "bad json", http.StatusBadRequest)
		return
	}
	request.Class = strings.TrimSpace(request.Class)
	request.Head = strings.TrimSpace(request.Head)
	request.Action = strings.TrimSpace(request.Action)
	request.EventID = strings.TrimSpace(request.EventID)
	request.PaneID = strings.TrimSpace(request.PaneID)
	if !participationClasses[request.Class] {
		http.Error(w, "class must be question or refusal", http.StatusBadRequest)
		return
	}
	if request.Head == "" || request.EventID == "" {
		http.Error(w, "head and event_id are required", http.StatusBadRequest)
		return
	}
	if len([]rune(request.Action)) > maxParticipationAction {
		request.Action = string([]rune(request.Action)[:maxParticipationAction])
	}
	title := request.Head + " needs you"
	body := request.Class
	if request.Action != "" {
		body = request.Class + " · " + request.Action
	}
	now := time.Now().UTC()
	result, err := s.pushM.Publish(r.Context(), push.PublishRequest{
		Key:       push.PushEventKey{EventID: request.EventID, PaneID: request.PaneID, Category: push.CategoryParticipation},
		Title:     title,
		Body:      body,
		CreatedAt: now,
		ExpiresAt: now.Add(5 * time.Minute),
	})
	if err != nil {
		s.logger.Warn("participation push failed", "error", err)
		http.Error(w, "publish failed", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusAccepted)
	_ = json.NewEncoder(w).Encode(map[string]int{"queued": result.Queued, "suppressed": result.Suppressed})
}

// bearerToken pulls the token out of an "Authorization: Bearer <token>" header.
func bearerToken(header string) string {
	const prefix = "Bearer "
	if len(header) >= len(prefix) && header[:len(prefix)] == prefix {
		return header[len(prefix):]
	}
	return ""
}
