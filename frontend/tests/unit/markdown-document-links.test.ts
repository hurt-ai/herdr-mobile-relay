import { describe, expect, it } from 'vitest';
import { fileLinkContext } from '../../src/lib/file-links';
import { safeMarkdownHtml } from '../../src/lib/markdown';
import { stateFromLocation, viewUrl } from '../../src/lib/router';

const relay = 'relay-1';
const documents = { cwd: '', documents: relay };
const docHref = (path: string) => viewUrl({ view: 'document', relayId: relay, path });

describe('links to Markdown documents in an answer', () => {
  it('turns a Markdown link to an absolute .md path into a link to the document screen', () => {
    const html = safeMarkdownHtml('See [the stage](/vault/plans/8.4_Stage.md) first.', '', documents);
    expect(html).toBe(`<p>See <a href="${docHref('/vault/plans/8.4_Stage.md')}" class="document-link">the stage</a> first.</p>`);
  });

  it('turns an inline-code absolute .md path into a link', () => {
    const html = safeMarkdownHtml('Read `/vault/plans/8.4_Stage.md`', '', documents);
    expect(html).toBe(`<p>Read <a href="${docHref('/vault/plans/8.4_Stage.md')}" class="document-link"><code>/vault/plans/8.4_Stage.md</code></a></p>`);
  });

  it('leaves paths as text when the message has no relay to ask', () => {
    expect(safeMarkdownHtml('Read `/vault/a.md` and [b](/vault/b.md)'))
      .toBe('<p>Read <code>/vault/a.md</code> and [b](/vault/b.md)</p>');
  });

  it('leaves relative paths and other file types as text', () => {
    expect(safeMarkdownHtml('Read `plans/a.md`, `/etc/passwd` and [c](/vault/c.txt)', '', documents))
      .toBe('<p>Read <code>plans/a.md</code>, <code>/etc/passwd</code> and [c](/vault/c.txt)</p>');
  });

  it('keeps web links opening outside the app', () => {
    expect(safeMarkdownHtml('[site](https://example.com/a.md)', '', documents))
      .toContain('href="https://example.com/a.md" target="_blank"');
  });
});

describe('the document screen route', () => {
  it('round-trips the relay and the path through the address', () => {
    const state = { view: 'document' as const, relayId: relay, path: '/vault/plans/8.4 Stage.md' };
    expect(stateFromLocation({ hash: viewUrl(state) })).toEqual(state);
  });

  it('falls back to the agent list for a broken document address', () => {
    expect(stateFromLocation({ hash: '#doc=%7Bbroken' })).toEqual({ view: 'agents' });
    expect(stateFromLocation({ hash: `#doc=${encodeURIComponent(JSON.stringify({ relayId: relay, path: 'relative.md' }))}` }))
      .toEqual({ view: 'agents' });
  });
});

describe('documents and the agent workspace links side by side', () => {
  const inWorkspace = { cwd: '/work/project', documents: relay };

  it('opens a document outside the agent workspace on the document screen', () => {
    const html = safeMarkdownHtml('Read `/vault/plans/a.md`', '', inWorkspace);
    expect(html).toContain('class="document-link"');
  });

  it('leaves a path inside the agent workspace to the workspace inspector', () => {
    const html = safeMarkdownHtml('Read `/work/project/docs/a.md`', '', inWorkspace);
    expect(html).not.toContain('class="document-link"');
    expect(html).toContain('/work/project/docs/a.md');
  });

  it('refuses a document link from a relay that offers none', () => {
    const html = safeMarkdownHtml('Read `/vault/plans/a.md` and [b](/vault/b.md)', '', { cwd: '/work/project' });
    expect(html).not.toContain('document-link');
  });
});

describe('which relay opens documents for an agent', () => {
  const agent = { cwd: '/work/project', relay_id: relay };

  it('names the relay when it offers documents, beside the workspace links', () => {
    expect(fileLinkContext(agent, { capabilities: ['workspace_inspection', 'document_files'], home: '/h' }))
      .toEqual({ cwd: '/work/project', home: '/h', documents: relay });
  });

  it('offers documents alone when the relay has no workspace inspection', () => {
    expect(fileLinkContext(agent, { capabilities: ['document_files'], home: '/h' })).toEqual({ cwd: '', documents: relay });
  });

  it('offers nothing when the relay has neither', () => {
    expect(fileLinkContext(agent, { capabilities: [], home: '/h' })).toBeNull();
  });
});
