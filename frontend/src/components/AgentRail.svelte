<script lang="ts">
  import AgentLogo from '$components/AgentLogo.svelte';
  import { agentStatusTone, displayName, hostLabel, tabName } from '$lib/agents';
  import type { Agent, RelayWorkspace } from '$lib/types';
  import { farmSections, herdHeader, railAgents } from '$lib/workspaces';

  let {
    agents,
    active,
    onopen,
    onjump,
    workspaces = [],
  }: {
    agents: Agent[];
    active: Agent;
    onopen: (agent: Agent) => void;
    onjump: () => void;
    workspaces?: RelayWorkspace[];
  } = $props();

  const sections = $derived(farmSections(agents, workspaces));
</script>

<aside class="agent-rail" aria-label="Agent navigation">
  <header>
    <strong>Agents</strong>
    <button type="button" onclick={onjump} aria-label="Search all agents" title="Search all agents">⌕</button>
  </header>
  <div class="agent-rail-groups">
    {#each sections as section (section.key)}
      {#each section.trees as tree (tree.workspace.key)}
        <section aria-label={herdHeader(tree.workspace)}>
          <h2 title={tree.workspace.cwd}>{herdHeader(tree.workspace)}</h2>
          {#each railAgents(tree.aggregate) as agent (agent.pane_id)}
            <button class:active={agent.pane_id === active.pane_id} type="button" aria-current={agent.pane_id === active.pane_id ? 'page' : undefined} onclick={() => onopen(agent)}>
              <span class="agent-identity">
                <AgentLogo agent={agent.agent} />
                <span class={`status-dot status-${agentStatusTone(agent)}`} aria-hidden="true"></span>
              </span>
              <span>
                <strong>{displayName(agent)}</strong>
                <small>{[tabName(agent), agent.session, hostLabel(agent) !== tree.workspace.host ? `@${hostLabel(agent)}` : ''].filter(Boolean).join(' · ')}</small>
              </span>
            </button>
          {/each}
        </section>
      {/each}
    {/each}
  </div>
</aside>
