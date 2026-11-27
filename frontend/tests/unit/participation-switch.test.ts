import { render, screen, waitFor } from '@testing-library/svelte';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import NotificationSettings from '$components/NotificationSettings.svelte';
import {
  defaultDevicePushPolicy,
  type DevicePushPolicy,
  type NotificationPlatformInfo,
  type PushPolicyChange,
} from '$lib/push-policy';
import { sendPushPolicy } from '$lib/push';
import { relayStore } from '$lib/store';
import { normalizePushPolicy } from '$lib/wire-normalizers';

const PLATFORM: NotificationPlatformInfo = {
  platform: 'android', installed: true, supports_push: true, permission: 'granted',
};

function renderWith(policy: DevicePushPolicy) {
  const changes: PushPolicyChange[] = [];
  render(NotificationSettings, {
    props: {
      scopes: [{
        relay_id: 'relay-desk', relay_label: 'Desk relay', device_id: 'device-1',
        device_label: 'Phone', current_device: true, policy,
      }],
      platform: PLATFORM,
      deliveryEnabled: true,
      onpolicychange: (change: PushPolicyChange) => { changes.push(change); },
    },
  });
  return changes;
}

afterEach(() => {
  vi.restoreAllMocks();
});

describe('farm questions and refusals', () => {
  it('shows its switch and saves it off with the other categories', async () => {
    const user = userEvent.setup();
    const changes = renderWith(defaultDevicePushPolicy('device-1'));

    const farm = screen.getByRole('switch', { name: 'Farm questions and refusals' }) as HTMLInputElement;
    expect(farm.checked).toBe(true);
    await user.click(farm);

    await waitFor(() => expect(changes).toHaveLength(1));
    const categories = changes[0].policy.categories as Record<string, boolean>;
    expect(categories.participation).toBe(false);
    expect(categories.question).toBe(true);
  });

  it('a save of another category keeps the farm events on', async () => {
    const user = userEvent.setup();
    const changes = renderWith(defaultDevicePushPolicy('device-1'));

    await user.click(screen.getByRole('switch', { name: 'Questions' }));
    await waitFor(() => expect(changes).toHaveLength(1));
    expect((changes[0].policy.categories as Record<string, boolean>).participation).toBe(true);
  });

  it('push_policy_set carries the farm switch', async () => {
    const send = vi.spyOn(relayStore, 'sendCommand').mockResolvedValue({ ok: true } as never);
    const policy = defaultDevicePushPolicy('device-1');
    (policy.categories as Record<string, boolean>).participation = false;
    await sendPushPolicy('relay-desk', policy);
    const command = send.mock.calls[0][1] as { policy: { categories: Record<string, boolean> } };
    expect(command.policy.categories.participation).toBe(false);
  });

  it('reads the switch the relay holds, off or absent', () => {
    const off = normalizePushPolicy({ device_id: 'device-1', categories: { participation: false } });
    expect((off?.categories as Record<string, boolean>).participation).toBe(false);
    const absent = normalizePushPolicy({ device_id: 'device-1', categories: { question: true } });
    expect((absent?.categories as Record<string, boolean>).participation).toBe(true);
  });
});
