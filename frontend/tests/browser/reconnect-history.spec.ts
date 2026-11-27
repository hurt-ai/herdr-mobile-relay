import { expect, test, type Page } from '@playwright/test';
import { closeSocket, connectFedora, handshake, server, setConversationFixture, socketCount } from '../support/journey-relay';

const CAPABILITIES = { capabilities: ['conversation_history'] };
const ANSWER = 'Answer recorded before the relay restarted';

// Pane generations live in the relay's memory, so a restarted relay numbers every pane from one again.
function supervisor(generation: number, session: string) {
  return {
    type: 'agents',
    agents: [{
      pane_id: 'w1:p1',
      status: 'idle',
      project: 'Supervisor',
      agent: 'claude',
      generation,
      conversation_history_available: Boolean(session),
      agent_session_id: session,
    }],
  };
}

async function reconnect(page: Page, snapshot: unknown) {
  await closeSocket(page, 0);
  await expect.poll(() => socketCount(page), { timeout: 15_000 }).toBe(2);
  await handshake(page, 1, CAPABILITIES);
  await server(page, 1, snapshot);
}

async function openSupervisor(page: Page, snapshot: unknown) {
  await connectFedora(page, CAPABILITIES);
  await setConversationFixture(page, { entries: [
    { id: 'answer', timestamp: '', role: 'assistant', text: ANSWER },
  ], total: 1 });
  await server(page, 0, snapshot);
  await page.getByRole('button', { name: 'Open Supervisor on Fedora' }).click();
}

test('an open conversation comes back after the relay restarts', async ({ page }) => {
  await openSupervisor(page, supervisor(3, 'session-1'));
  await expect(page.getByText(ANSWER, { exact: true })).toBeVisible();

  await reconnect(page, supervisor(1, 'session-1'));

  await expect(page.getByRole('main', { name: 'Opening agent' })).toHaveCount(0);
  await expect(page.getByText(ANSWER, { exact: true })).toBeVisible();
});

test('a terminal opened before history existed offers the conversation after the relay restarts', async ({ page }) => {
  await openSupervisor(page, supervisor(1, ''));
  await expect(page.getByRole('main', { name: 'Terminal for Supervisor' })).toBeVisible();

  await reconnect(page, supervisor(1, 'session-after-restart'));

  await expect(page.getByRole('main', { name: 'Terminal for Supervisor' })).toBeVisible();
  await expect(page.getByRole('button', { name: 'Conversation history' })).toBeEnabled();
});

test('a new session that started while the phone was away is not adopted silently', async ({ page }) => {
  await openSupervisor(page, supervisor(3, 'session-1'));
  await expect(page.getByText(ANSWER, { exact: true })).toBeVisible();

  await reconnect(page, supervisor(4, 'session-2'));

  await expect(page.getByText(ANSWER, { exact: true })).toHaveCount(0);
});

test('an agent the person switched to the terminal stays in the terminal after reconnecting', async ({ page }) => {
  await openSupervisor(page, supervisor(3, 'session-1'));
  await expect(page.getByText(ANSWER, { exact: true })).toBeVisible();
  await page.getByRole('button', { name: 'Terminal view' }).click();
  await expect(page.getByRole('main', { name: 'Terminal for Supervisor' })).toBeVisible();

  await reconnect(page, supervisor(1, 'session-1'));

  await expect(page.getByRole('main', { name: 'Terminal for Supervisor' })).toBeVisible();
  await expect(page.getByText(ANSWER, { exact: true })).toHaveCount(0);
});
