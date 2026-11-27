import { describe, expect, it, vi } from 'vitest';
import { render, screen } from '@testing-library/svelte';
import AgentList from '$components/AgentList.svelte';
import { farmSections } from '$lib/workspaces';
import { sortedAgents } from '$lib/agents';
import { agentListMode } from '$lib/preferences';
import type { Agent, RelayWorkspace } from '$lib/types';

function agent(
  relayId: string,
  relayLabel: string,
  rawPaneId: string,
  extra: Partial<Agent> = {},
): Agent {
  return {
    relay_id: relayId,
    relay_label: relayLabel,
    raw_pane_id: rawPaneId,
    pane_id: `${relayId}::${rawPaneId}`,
    status: 'idle',
    ...extra,
  } as Agent;
}

function workspace(
  relayId: string,
  relayLabel: string,
  workspaceId: string,
  label: string,
  number: number,
): RelayWorkspace {
  return {
    relay_id: relayId,
    relay_label: relayLabel,
    workspace_id: workspaceId,
    number,
    label,
    focused: false,
    pane_count: 0,
    tab_count: 0,
    active_tab_id: '',
    agent_status: '',
    cwd: `/srv/${label}`,
    worktree: null,
  };
}

const workspaces = [
  workspace('atlas', 'Atlas', 'herd-a', 'herd_a', 1),
  workspace('boreal', 'Boreal', 'herd-b', 'herd_b', 1),
];

// tab_order is the desktop visual position; 'mid' deliberately has none.
function roster(zetaActivity: number): Agent[] {
  return [
    agent('atlas', 'Atlas', 'p-sup', {
      project: 'supervisor', tab_id: 't1', tab_label: 'supervisor', tab_number: 1, tab_order: 1,
      workspace_id: 'herd-a', cwd: '/srv/herd_a', last_active_at: 10,
    }),
    agent('atlas', 'Atlas', 'p-zeta', {
      project: 'zeta', tab_id: 't2', tab_label: 'zeta', tab_number: 2, tab_order: 2,
      workspace_id: 'herd-a', cwd: '/srv/herd_a', last_active_at: zetaActivity,
    }),
    agent('atlas', 'Atlas', 'p-alpha', {
      project: 'alpha', tab_id: 't3', tab_label: 'alpha', tab_number: 3, tab_order: 3,
      workspace_id: 'herd-a', cwd: '/srv/herd_a', last_active_at: 30,
    }),
    agent('atlas', 'Atlas', 'p-mid', {
      project: 'mid', tab_id: 't4', tab_label: 'mid', tab_number: 4,
      workspace_id: 'herd-a', cwd: '/srv/herd_a', last_active_at: 40,
    }),
    agent('boreal', 'Boreal', 'p-helper', {
      project: 'helper', tab_id: 'u1', tab_label: 'helper', tab_number: 1, tab_order: 1,
      workspace_id: 'herd-b', cwd: '/srv/herd_b', last_active_at: 50,
    }),
  ];
}

function farmShape(agents: Agent[]): unknown {
  return farmSections(agents, workspaces).map((section) => ({
    host: section.host,
    herds: section.trees.map((tree) => ({
      label: tree.workspace.label,
      tabs: tree.workspace.tabs.map((tab) => tab.label),
    })),
  }));
}

describe('farm mode ordering', () => {
  it('groups hosts and herds, and orders tabs by tab_order with the missing one last by name', () => {
    expect(farmShape(roster(20))).toEqual([
      {
        host: 'Atlas',
        herds: [{ label: 'herd_a', tabs: ['supervisor', 'zeta', 'alpha', 'mid'] }],
      },
      {
        host: 'Boreal',
        herds: [{ label: 'herd_b', tabs: ['helper'] }],
      },
    ]);
  });

  it('keeps the farm order stable when activity changes', () => {
    expect(farmShape(roster(9_999_999))).toEqual(farmShape(roster(1)));
  });

  it('lets the activity feed react to the same change the farm order ignores', () => {
    const quiet = sortedAgents(roster(20)).map((row) => row.pane_id);
    const loud = sortedAgents(roster(9_999_999)).map((row) => row.pane_id);
    expect(loud).not.toEqual(quiet);
    expect(loud[0]).toBe('atlas::p-zeta');
  });

  it('keeps every agent reachable, including tabs without tab_order', () => {
    const agents = roster(20);
    const total = farmSections(agents, workspaces)
      .reduce((sum, section) => sum + section.trees.reduce(
        (inner, tree) => inner + tree.workspace.tabs.reduce((tabs, tab) => tabs + tab.agents.length, 0),
        0,
      ), 0);
    expect(total).toBe(agents.length);
  });
});

describe('AgentList mode switch', () => {
  const relays = [
    { id: 'atlas', label: 'Atlas', url: 'wss://atlas', token: '' },
    { id: 'boreal', label: 'Boreal', url: 'wss://boreal', token: '' },
  ];

  it('renders host sections and tabs in the DOM in tab_order', () => {
    agentListMode.set('farm');
    const { container } = render(AgentList, {
      agents: roster(20), relays, workspaces, responding: new Set<string>(), onopen: vi.fn(),
    });
    const hosts = [...container.querySelectorAll('section.agent-section > h2.section-heading')]
      .map((heading) => heading.textContent);
    expect(hosts).toEqual(['Atlas', 'Boreal']);
    const tabs = [...container.querySelectorAll('.workspace-tab h3')]
      .map((heading) => heading.textContent);
    expect(tabs).toEqual(['supervisor', 'zeta', 'alpha', 'mid', 'helper']);
  });

  it('renders host sections in farm mode and the status feed in activity mode', () => {
    const blocked = agent('atlas', 'Atlas', 'p-blocked', {
      project: 'relay', agent: 'codex', status: 'blocked',
      attention_kind: 'approval', attention_capable: true,
      command: 'Run make check?', options: ['Approve once', 'Deny'],
      tab_id: 't1', tab_label: 'supervisor', tab_number: 1, tab_order: 1,
      workspace_id: 'herd-a', cwd: '/srv/herd_a',
    });
    const agents = [...roster(20), blocked];

    agentListMode.set('farm');
    const farm = render(AgentList, {
      agents, relays, workspaces, responding: new Set<string>(), onopen: vi.fn(),
    });
    expect(screen.getByRole('heading', { name: 'Atlas' })).toBeInTheDocument();
    expect(screen.getByRole('heading', { name: 'Boreal' })).toBeInTheDocument();
    expect(screen.queryByText('Needs input')).not.toBeInTheDocument();
    // The blocked agent stays actionable inside its herd instead of a status section.
    expect(screen.getByRole('button', { name: 'Approve once' })).toBeInTheDocument();
    farm.unmount();

    agentListMode.set('activity');
    render(AgentList, {
      agents, relays, workspaces, responding: new Set<string>(), onopen: vi.fn(),
    });
    expect(screen.getByText('Needs input')).toBeInTheDocument();
    expect(screen.queryByRole('heading', { name: 'Boreal' })).not.toBeInTheDocument();
  });
});
