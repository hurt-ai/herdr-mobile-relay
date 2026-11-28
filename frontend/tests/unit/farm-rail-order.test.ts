import { render, screen } from '@testing-library/svelte';
import { describe, expect, it } from 'vitest';
import AgentRail from '$components/AgentRail.svelte';
import { farmSections, herdHeader, railAgents } from '$lib/workspaces';
import type { Agent, RelayWorkspace } from '$lib/types';
import { makeAgent } from '../support/relay';

const work: RelayWorkspace = {
  relay_id: 'box', relay_label: 'box', workspace_id: 'work', number: 1,
  label: 'work', focused: true, pane_count: 2, tab_count: 2,
  active_tab_id: 'box::a', agent_status: 'idle', cwd: '/w/work',
};

function head(tabId: string, order: number, active: number, name: string): Agent {
  return makeAgent({
    relay_id: 'box', relay_label: 'box', raw_pane_id: tabId, terminal_id: tabId,
    name, workspace_id: 'work', tab_id: `box::${tabId}`, tab_order: order,
    last_active_at: active, status: 'idle' as never,
  });
}

// The stale tab has the lower tab_order, the fresh one the higher: activity order and
// tab order disagree, and the rail must follow tab order.
const a = head('a', 4, 100, 'a');
const b = head('b', 6, 900, 'b');

describe('farm order in the agents rail', () => {
  it('names the group header with the machine and the herd', () => {
    const [group] = farmSections([a, b], [work])[0].trees;
    expect(herdHeader(group.workspace)).toBe('box · work');
  });

  it('orders heads by tab_order when activity says otherwise', () => {
    const [group] = farmSections([a, b], [work])[0].trees;
    expect(railAgents(group.workspace).map((agent) => agent.raw_pane_id)).toEqual(['a', 'b']);
  });

  it('lists every machine as a section and herds by workspace number', () => {
    const sections = farmSections([a, b], [work]);
    expect(sections.map((section) => section.host)).toEqual(['box']);
  });

  it('renders the rail with the farm header and head order', () => {
    render(AgentRail, { agents: [b, a], active: a, onopen: () => {}, onjump: () => {}, workspaces: [work] });
    const headings = screen.getAllByText('box · work');
    expect(headings.length).toBeGreaterThan(0);
    const names = screen.getAllByRole('button')
      .map((button) => button.textContent ?? '')
      .filter((text) => text.includes('a') || text.includes('b'));
    expect(names[0]).toContain('a');
    expect(names[names.length - 1]).toContain('b');
  });
});
