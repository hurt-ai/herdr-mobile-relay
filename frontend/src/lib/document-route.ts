// The address of the document screen; kept free of imports so markdown rendering does not pull in the router.
export interface DocumentRoute {
  relayId: string;
  path: string;
}

export function documentHash(route: DocumentRoute): string {
  return `#doc=${encodeURIComponent(JSON.stringify({ relayId: route.relayId, path: route.path }))}`;
}

export function parseDocumentHash(hash: string): DocumentRoute | null | undefined {
  const match = hash.match(/^#doc=(.+)$/);
  if (!match) return undefined;
  try {
    const target = JSON.parse(decodeURIComponent(match[1])) as Record<string, unknown>;
    if (typeof target.relayId === 'string' && target.relayId && typeof target.path === 'string' && target.path.startsWith('/')) {
      return { relayId: target.relayId, path: target.path };
    }
  } catch {
    // A broken address is refused below.
  }
  return null;
}
