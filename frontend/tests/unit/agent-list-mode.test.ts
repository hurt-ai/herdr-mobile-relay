import { afterEach, describe, expect, it } from 'vitest';
import { readAgentListMode, setAgentListMode } from '$lib/preferences';
import { AGENT_LIST_MODE_KEY } from '$lib/config';

describe('agent list mode preference', () => {
  afterEach(() => {
    localStorage.removeItem(AGENT_LIST_MODE_KEY);
  });

  it('defaults to farm when nothing is stored', () => {
    expect(readAgentListMode({ getItem: () => null })).toBe('farm');
  });

  it('reads a stored activity choice', () => {
    const saved = { getItem: (key: string) => (key === AGENT_LIST_MODE_KEY ? 'activity' : null) };
    expect(readAgentListMode(saved)).toBe('activity');
  });

  it('falls back to farm on an unknown stored value', () => {
    expect(readAgentListMode({ getItem: () => 'sideways' })).toBe('farm');
  });

  it('persists the choice so a fresh read after reload sees it', () => {
    setAgentListMode('activity');
    expect(localStorage.getItem(AGENT_LIST_MODE_KEY)).toBe('activity');
    expect(readAgentListMode()).toBe('activity');
    setAgentListMode('farm');
    expect(readAgentListMode()).toBe('farm');
  });
});
