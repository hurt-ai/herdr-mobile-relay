<script lang="ts">
  import { safeMarkdownHtml } from '$lib/markdown';
  import { loadDocument } from '$lib/documents';

  let { relayId, path }: { relayId: string; path: string } = $props();

  const name = $derived(path.split('/').pop() || path);
  const document = $derived(loadDocument(relayId, path));
</script>

<main class="page document-view" aria-labelledby="document-title">
  <h2 id="document-title">{name}</h2>
  <p class="document-path">{path}</p>
  {#await document}
    <div class="empty-state" role="status">Loading document…</div>
  {:then file}
    <div class="conversation-markdown">{@html safeMarkdownHtml(file.text || '', '', { cwd: '', documents: relayId })}</div>
  {:catch error}
    <p role="alert">{error instanceof Error ? error.message : 'The document could not be opened.'}</p>
  {/await}
</main>

<style>
  .document-path {
    overflow-wrap: anywhere;
    opacity: 0.7;
    font-size: 0.85em;
  }
</style>
