import { describe, expect, it } from 'vitest';
import { relayNeedsManualBootstrap } from '$lib/updates';

function connection(capabilities: string[]) {
  return { capabilities } as unknown as Parameters<typeof relayNeedsManualBootstrap>[0];
}

describe('a relay updated by hand', () => {
  it('is not reported as needing a one-time manual update', () => {
    expect(relayNeedsManualBootstrap(connection(['updates_managed_locally']))).toBe(false);
  });

  it('while a relay without phone-driven updates and without the mark still is', () => {
    expect(relayNeedsManualBootstrap(connection([]))).toBe(true);
  });

  it('and a relay with phone-driven updates is not', () => {
    expect(relayNeedsManualBootstrap(connection(['self_update']))).toBe(false);
  });
});
