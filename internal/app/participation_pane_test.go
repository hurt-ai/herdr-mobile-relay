package app

import (
	"net/http"
	"strings"
	"testing"
)

// postParticipation sends one participation event through the real entry and delivers what it queued.
func (s *ntfyLinkStand) postParticipation(t *testing.T, body string) []string {
	t.Helper()
	if err := s.server.storePhoneAppOrigin("https://app.example"); err != nil {
		t.Fatal(err)
	}
	rec := postHuman(t, s.server.handleHumanParticipation, "", body)
	if rec.Code != http.StatusAccepted {
		t.Fatalf("POST /human/participation = %d %q, want 202", rec.Code, rec.Body.String())
	}
	if _, err := s.server.pushM.RunOnce(t.Context()); err != nil {
		t.Fatal(err)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]string(nil), s.got...)
}

func TestAParticipationEventWithAPaneOpensThatHead(t *testing.T) {
	stand := newNTFYLinkStand(t)
	clicks := stand.postParticipation(t,
		`{"class":"question","head":"team/agent","action":"deploy?","event_id":"261117-0700","pane_id":"w3:pB5"}`)
	if len(clicks) != 1 {
		t.Fatalf("ntfy received %d publications, want 1", len(clicks))
	}
	assertClickOpensPaneOn(t, clicks[0], "https://app.example", "probe-host")
}

func TestAParticipationEventWithoutAPaneStillGoesAndOpensTheRoot(t *testing.T) {
	stand := newNTFYLinkStand(t)
	clicks := stand.postParticipation(t,
		`{"class":"refusal","head":"team/agent","action":"rm -rf build","event_id":"261117-0701"}`)
	if len(clicks) != 1 {
		t.Fatalf("ntfy received %d publications, want 1", len(clicks))
	}
	if clicks[0] != "https://app.example/" {
		t.Errorf("click = %q, want the app root", clicks[0])
	}
	if strings.Contains(clicks[0], "#notify=") {
		t.Errorf("an event without a pane points at a pane: %q", clicks[0])
	}
}
