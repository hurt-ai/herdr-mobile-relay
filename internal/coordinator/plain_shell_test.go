package coordinator

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/0cv/herdr-mobile-relay/internal/herdr"
)

// A pane herdr lists without an agent reaches the phone as a plain shell row,
// so the phone can open its terminal; agent.list stays the only source of agent kind.
func TestPlainShellPanesAreListedAndMarked(t *testing.T) {
	for _, mode := range []string{"poll", "event"} {
		t.Run(mode, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
			defer cancel()
			socket := startSocketFixture(t, func(method string) (any, string) {
				switch method {
				case "agent.list":
					return json.RawMessage(`{"type":"agent_list","agents":[{"pane_id":"agent","terminal_id":"agent-terminal","workspace_id":"workspace","tab_id":"tab","agent":"claude","agent_status":"idle","cwd":"/home/example/app"}]}`), ""
				case "pane.list":
					return json.RawMessage(`{"type":"pane_list","panes":[{"pane_id":"agent","terminal_id":"agent-terminal","workspace_id":"workspace","tab_id":"tab","agent":"claude","cwd":"/home/example/app"},{"pane_id":"shell","terminal_id":"shell-terminal","workspace_id":"workspace","tab_id":"tab","name":"Shell","cwd":"/home/example/logs"}]}`), ""
				case "workspace.list":
					return json.RawMessage(`{"type":"workspace_list","workspaces":[]}`), ""
				case "tab.list":
					return json.RawMessage(`{"type":"tab_list","tabs":[]}`), ""
				default:
					t.Errorf("unexpected method %s", method)
					return nil, "unsupported"
				}
			})
			client := herdr.NewClient("unused", socket)
			t.Cleanup(func() { _ = client.Close() })
			state := testState()
			poller := NewPoller(client, state, time.Second, testLogger())
			if mode == "poll" {
				poller.poll(ctx)
			} else {
				topology := herdr.TopologySnapshot{Panes: []herdr.Pane{
					{ID: "agent", TerminalID: "agent-terminal", TabID: "tab", WorkspaceID: "workspace", Agent: "claude"},
					{ID: "shell", TerminalID: "shell-terminal", TabID: "tab", WorkspaceID: "workspace", Agent: "hermes", Cwd: "/home/example/logs"},
				}}
				poller.commitEventTopology(ctx, topology, state.RevisionCounter())
			}

			shell, ok := state.Agent("shell")
			if !ok {
				t.Fatal("pane without an agent is missing from the phone list")
			}
			if !shell.PlainShell || shell.Agent != "" || shell.TerminalID != "shell-terminal" || shell.Project != "logs" {
				t.Fatalf("shell row is not a plain shell with its own terminal: %+v", shell)
			}
			agent, ok := state.Agent("agent")
			if !ok || agent.PlainShell || agent.Agent != "claude" {
				t.Fatalf("agent row changed by shell listing: %+v present=%v", agent, ok)
			}
		})
	}
}
