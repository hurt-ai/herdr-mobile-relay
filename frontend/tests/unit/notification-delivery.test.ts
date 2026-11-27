import { render, screen, waitFor, within } from '@testing-library/svelte';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import NotificationSettings from '$components/NotificationSettings.svelte';
import {
  defaultDevicePushPolicy,
  type DevicePushPolicy,
  type NotificationPlatformInfo,
  type NotificationPolicyScope,
  type PushPolicyChange,
} from '$lib/push-policy';
import { sendPushPolicy } from '$lib/push';
import * as wireNormalizers from '$lib/wire-normalizers';
import { relayStore } from '$lib/store';

const TOPIC = 'secret-topic-7f3a';
const NTFY_URL = 'https://ntfy.example';

// A phone that never subscribed its browser: the delivery choice must still be reachable.
const PLATFORM: NotificationPlatformInfo = {
  platform: 'android', installed: true, supports_push: true, permission: 'default',
};

function scopeWith(policy: Partial<DevicePushPolicy> = {}): NotificationPolicyScope {
  return {
    relay_id: 'relay-desk',
    relay_label: 'Desk relay',
    device_id: 'device-1',
    device_label: 'Phone',
    current_device: true,
    policy: { ...defaultDevicePushPolicy('device-1'), ...policy } as DevicePushPolicy,
  };
}

function renderSettings(scope: NotificationPolicyScope) {
  const changes: PushPolicyChange[] = [];
  render(NotificationSettings, {
    props: {
      scopes: [scope],
      platform: PLATFORM,
      deliveryEnabled: false,
      onpolicychange: (change: PushPolicyChange) => { changes.push(change); },
    },
  });
  return changes;
}

afterEach(() => {
  vi.restoreAllMocks();
});

describe('notification delivery choice', () => {
  it('lets a phone without a browser subscription choose our ntfy server and saves address and topic', async () => {
    const user = userEvent.setup();
    const changes = renderSettings(scopeWith());

    const delivery = screen.getByRole('group', { name: 'Delivery' });
    await user.click(within(delivery).getByRole('radio', { name: 'Our server (ntfy)' }));
    await user.type(screen.getByLabelText('ntfy server address'), NTFY_URL);
    await user.type(screen.getByLabelText('ntfy topic'), TOPIC);
    await user.click(screen.getByRole('button', { name: 'Save delivery' }));

    await waitFor(() => expect(changes).toHaveLength(1));
    expect(changes[0].policy).toMatchObject({ delivery: 'ntfy', ntfy_url: NTFY_URL, ntfy_topic: TOPIC });
  });

  it('keeps the topic a password field and never prints it', async () => {
    const user = userEvent.setup();
    renderSettings(scopeWith({ delivery: 'ntfy', ntfy_url: NTFY_URL, ntfy_topic: TOPIC } as Partial<DevicePushPolicy>));

    const topic = screen.getByLabelText('ntfy topic') as HTMLInputElement;
    expect(topic.type).toBe('password');
    expect(document.body.textContent || '').not.toContain(TOPIC);
    await user.click(topic);
    expect(document.body.textContent || '').not.toContain(TOPIC);
  });

  it('does not save ntfy delivery without a topic', async () => {
    const user = userEvent.setup();
    const changes = renderSettings(scopeWith());

    await user.click(screen.getByRole('radio', { name: 'Our server (ntfy)' }));
    await user.type(screen.getByLabelText('ntfy server address'), NTFY_URL);
    expect(screen.getByRole('button', { name: 'Save delivery' })).toBeDisabled();
    expect(changes).toHaveLength(0);
  });

  it('switching back to the browser saves at once', async () => {
    const user = userEvent.setup();
    const changes = renderSettings(scopeWith({ delivery: 'ntfy', ntfy_url: NTFY_URL, ntfy_topic: TOPIC } as Partial<DevicePushPolicy>));

    await user.click(screen.getByRole('radio', { name: 'Browser' }));
    await waitFor(() => expect(changes).toHaveLength(1));
    expect(changes[0].policy).toMatchObject({ delivery: 'browser' });
  });

  it('shows the event categories to a device that hears through ntfy', () => {
    renderSettings(scopeWith({ delivery: 'ntfy', ntfy_url: NTFY_URL, ntfy_topic: TOPIC } as Partial<DevicePushPolicy>));
    expect(screen.getByRole('group', { name: 'Notification categories' })).toBeInTheDocument();
  });
});

describe('delivery travels with the policy', () => {
  it('push_policy_set carries delivery, address and topic', async () => {
    const send = vi.spyOn(relayStore, 'sendCommand').mockResolvedValue({ ok: true } as never);
    const policy = {
      ...defaultDevicePushPolicy('device-1'), delivery: 'ntfy', ntfy_url: NTFY_URL, ntfy_topic: TOPIC,
    } as DevicePushPolicy;
    await sendPushPolicy('relay-desk', policy);
    expect(send).toHaveBeenCalledTimes(1);
    const command = send.mock.calls[0][1] as { policy: Record<string, unknown> };
    expect(command.policy).toMatchObject({ delivery: 'ntfy', ntfy_url: NTFY_URL, ntfy_topic: TOPIC });
  });

  it('a policy from the relay keeps its delivery when the app reads it', () => {
    const normalize = (wireNormalizers as Record<string, unknown>).normalizePushPolicy as
      ((value: unknown) => DevicePushPolicy | null) | undefined;
    expect(typeof normalize, 'the app has no reader for the relay policy').toBe('function');
    const policy = normalize!({
      device_id: 'device-1', locale: 'en', categories: {}, settle_ms: 0, cooldown_ms: 0,
      delivery: 'ntfy', ntfy_url: NTFY_URL, ntfy_topic: TOPIC,
    });
    expect(policy).toMatchObject({ delivery: 'ntfy', ntfy_url: NTFY_URL, ntfy_topic: TOPIC });
  });
});
