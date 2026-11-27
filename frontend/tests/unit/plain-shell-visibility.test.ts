import { describe, expect, it } from 'vitest';
import { visibleAgents } from '$lib/agents';
import { readShowPlainShells } from '$lib/preferences';
import { SHOW_PLAIN_SHELLS_KEY } from '$lib/config';
import type { Agent } from '$lib/types';

function row(raw: string, extra: Partial<Agent> = {}): Agent {
  return { relay_id: 'relay', relay_label: 'Relay', raw_pane_id: raw, pane_id: `relay::${raw}`, ...extra } as Agent;
}

describe('panes without an agent', () => {
  const agent = row('agent', { agent: 'claude', status: 'idle' });
  const unknownKind = row('unknown', { agent: '', status: 'idle' });
  const shell = row('shell', { agent: '', plain_shell: true });

  it('stay hidden while the setting is off, agents with an unknown kind still show', () => {
    expect(visibleAgents([agent, unknownKind, shell], false).map((a) => a.raw_pane_id)).toEqual(['agent', 'unknown']);
  });

  it('show beside the agents when the setting is on', () => {
    expect(visibleAgents([agent, unknownKind, shell], true).map((a) => a.raw_pane_id)).toEqual(['agent', 'unknown', 'shell']);
  });

  it('default to hidden and remember the choice', () => {
    const empty = { getItem: () => null };
    const saved = { getItem: (key: string) => (key === SHOW_PLAIN_SHELLS_KEY ? '1' : null) };
    expect(readShowPlainShells(empty)).toBe(false);
    expect(readShowPlainShells(saved)).toBe(true);
  });
});
