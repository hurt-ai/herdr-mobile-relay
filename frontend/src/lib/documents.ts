import { CommandError } from './command-error';
import { relayStore } from './store';
import type { WorkspaceFile } from './types';

// Reads a Markdown file by absolute path from the folders the relay was given; the agent's workspace plays no part.
export async function loadDocument(relayId: string, path: string): Promise<WorkspaceFile> {
  const result = await relayStore.sendCommand(relayId, { type: 'document_file', path }, 20_000);
  const data = result.data as unknown as WorkspaceFile;
  if (!data || data.path !== path || data.kind !== 'text' || typeof data.text !== 'string') {
    throw new CommandError('Relay returned an invalid document.');
  }
  return data;
}
