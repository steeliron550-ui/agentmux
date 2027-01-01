<script lang="ts">
  import TreeNodeItem from './TreeNodeItem.svelte';
  import { appStore } from '../stores/app.svelte';
  import type { TreeNode } from '../types';

  let {
    node,
    depth = 0,
  }: {
    node: TreeNode;
    depth?: number;
  } = $props();

  let expanded = $state(true);

  const isSelected = $derived(
    (node.kind === 'live' &&
      Boolean(node.tmux_session_id) &&
      node.tmux_session_id === appStore.selectedTmuxSessionID) ||
      node.node_key === appStore.selectedNodeKey,
  );

  const hasChildren = $derived((node.children?.length ?? 0) > 0);

  function badgeColor(n: TreeNode): string {
    if (n.profile_color) return n.profile_color;
    if (n.agent_type === 'claude') return '#D97706';
    if (n.agent_type === 'shell') return '#64748B';
    if (n.agent_type === 'agy') return '#1565C0';
    return '#6B7280';
  }

  function badgeLabel(n: TreeNode): string {
    if (n.profile_id) return n.profile_id;
    if (n.agent_type === 'claude') return 'claude';
    if (n.agent_type === 'shell') return 'sh';
    return n.agent_type || 'term';
  }

  function stateLabel(n: TreeNode): string {
    switch (n.state) {
      case 'working':
        return '运行中';
      case 'waiting_input':
        return '待审批/输入';
      case 'done':
        return '已完成 (未读)';
      case 'idle':
        return '空闲';
      case 'ghost':
        return '历史骨架';
      default:
        return n.state;
    }
  }

  function handleSelect(): void {
    void appStore.selectNode(node);
  }
</script>

<div class="tree-branch">
  <!-- svelte-ignore a11y_no_static_element_interactions -->
  <div
    class="tree-row"
    class:selected={isSelected}
    class:ghost={node.kind === 'ghost'}
    class:waiting={node.kind === 'live' && node.state === 'waiting_input'}
    class:done={node.kind === 'live' && (node.state === 'done' || node.unread_done)}
    style="padding-left: {8 + depth * 14}px"
    onclick={handleSelect}
    role="treeitem"
    aria-selected={isSelected}
    tabindex="0"
    onkeydown={(e) => {
      if (e.key === 'Enter' || e.key === ' ') {
        e.preventDefault();
        handleSelect();
      }
    }}
  >
    <button
      type="button"
      class="chevron-btn"
      class:invisible={!hasChildren}
      onclick={(e) => {
        e.stopPropagation();
        expanded = !expanded;
      }}
      aria-label={expanded ? '折叠子节点' : '展开子节点'}
      tabindex={hasChildren ? 0 : -1}
    >
      {expanded ? '▾' : '▸'}
    </button>

    {#if node.kind === 'live'}
      <span
        class="state-dot state-{node.state}"
        title={stateLabel(node) + (node.state_detail ? `: ${node.state_detail}` : '')}
      ></span>
    {:else}
      <span class="ghost-dot" title="历史骨架节点 (无活跃终端)"></span>
    {/if}

    <span
      class="profile-badge"
      class:ghost-badge={node.kind === 'ghost'}
      style="--badge-color: {badgeColor(node)}"
    >
      {badgeLabel(node)}
    </span>

    <span class="node-title" title={node.title || node.tmux_session_name || node.node_key}>
      {node.title || node.tmux_session_name || node.node_key}
    </span>

    {#if node.pending_sync}
      <span
        class="pending-badge"
        class:failed={node.pending_status === 'failed'}
        title={node.pending_status === 'failed'
          ? '父子关系同步失败，可手动调整'
          : '正在等待 AgentsView 入库同步父子关系'}
      >
        {node.pending_status === 'failed' ? '!' : '↻'}
      </span>
    {/if}

    {#if node.kind === 'live' && node.state === 'waiting_input'}
      <span class="urgent-tag">待处理</span>
    {/if}

    {#if node.project}
      <span
        class="project-tag"
        style={node.project_color ? `--proj-color: ${node.project_color}` : ''}
      >
        {node.project}
      </span>
    {/if}
  </div>

  {#if hasChildren && expanded}
    <div class="tree-children" role="group">
      {#each node.children as child (child.node_key)}
        <TreeNodeItem
          node={child}
          depth={depth + 1}
        />
      {/each}
    </div>
  {/if}
</div>

<style>
  .tree-branch {
    position: relative;
  }

  .tree-row {
    position: relative;
    display: flex;
    align-items: center;
    gap: 5px;
    min-height: 30px;
    padding: 4px 8px 4px 8px;
    border-radius: 6px;
    margin: 1px 4px;
    cursor: pointer;
    user-select: none;
    font-size: 12.5px;
    color: var(--text-primary);
    transition: background-color 0.12s ease;
  }

  .tree-row:hover {
    background: var(--bg-hover);
  }

  .tree-row.selected {
    background: var(--bg-selected);
    box-shadow: inset 2px 0 0 var(--accent);
  }

  .tree-row.waiting {
    background: rgba(249, 115, 22, 0.12);
  }

  .tree-row.waiting.selected {
    background: rgba(249, 115, 22, 0.22);
    box-shadow: inset 2px 0 0 #f97316;
  }

  .tree-row.done:not(.selected) {
    background: rgba(34, 197, 94, 0.08);
  }

  .tree-row.ghost {
    color: var(--text-muted);
    opacity: 0.78;
  }

  .tree-row.ghost:hover {
    opacity: 0.96;
  }

  .chevron-btn {
    width: 14px;
    height: 16px;
    padding: 0;
    border: none;
    background: transparent;
    color: var(--text-muted);
    cursor: pointer;
    font-size: 11px;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    flex-shrink: 0;
  }

  .chevron-btn.invisible {
    visibility: hidden;
  }

  .state-dot {
    width: 8px;
    height: 8px;
    border-radius: 50%;
    flex-shrink: 0;
    background: #6e7681;
  }

  .state-dot.state-working {
    background: #06b6d4;
    box-shadow: 0 0 0 0 rgba(6, 182, 212, 0.7);
    animation: pulse-cyan 1.6s infinite;
  }

  .state-dot.state-waiting_input {
    background: #f97316;
    box-shadow: 0 0 0 0 rgba(249, 115, 22, 0.8);
    animation: pulse-orange 1.2s infinite;
  }

  .state-dot.state-done {
    background: #22c55e;
    box-shadow: 0 0 6px rgba(34, 197, 94, 0.7);
  }

  .state-dot.state-idle,
  .state-dot.state-shell,
  .state-dot.state-other {
    background: #64748b;
    opacity: 0.65;
  }

  .ghost-dot {
    width: 8px;
    height: 8px;
    border-radius: 50%;
    border: 1.5px dashed var(--text-muted);
    flex-shrink: 0;
    box-sizing: border-box;
  }

  @keyframes pulse-cyan {
    0% {
      box-shadow: 0 0 0 0 rgba(6, 182, 212, 0.7);
    }
    70% {
      box-shadow: 0 0 0 5px rgba(6, 182, 212, 0);
    }
    100% {
      box-shadow: 0 0 0 0 rgba(6, 182, 212, 0);
    }
  }

  @keyframes pulse-orange {
    0% {
      box-shadow: 0 0 0 0 rgba(249, 115, 22, 0.85);
    }
    70% {
      box-shadow: 0 0 0 6px rgba(249, 115, 22, 0);
    }
    100% {
      box-shadow: 0 0 0 0 rgba(249, 115, 22, 0);
    }
  }

  .profile-badge {
    font-size: 10px;
    font-weight: 700;
    line-height: 1.3;
    padding: 1px 5px;
    border-radius: 4px;
    background: color-mix(in srgb, var(--badge-color) 20%, transparent);
    color: var(--badge-color);
    border: 1px solid color-mix(in srgb, var(--badge-color) 45%, transparent);
    flex-shrink: 0;
  }

  .profile-badge.ghost-badge {
    border-style: dashed;
    opacity: 0.75;
  }

  .node-title {
    flex: 1;
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    font-weight: 500;
  }

  .pending-badge {
    font-size: 11px;
    color: #38bdf8;
    animation: spin 1.6s linear infinite;
    flex-shrink: 0;
  }

  .pending-badge.failed {
    color: #f87171;
    animation: none;
    font-weight: 700;
  }

  @keyframes spin {
    from {
      transform: rotate(0deg);
    }
    to {
      transform: rotate(360deg);
    }
  }

  .urgent-tag {
    font-size: 10px;
    font-weight: 700;
    color: #fb923c;
    background: rgba(249, 115, 22, 0.18);
    border: 1px solid rgba(249, 115, 22, 0.4);
    border-radius: 4px;
    padding: 0 4px;
    flex-shrink: 0;
  }

  .project-tag {
    font-size: 10px;
    color: var(--proj-color, var(--text-muted));
    background: var(--bg-chip);
    border-radius: 4px;
    padding: 1px 5px;
    max-width: 72px;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    flex-shrink: 0;
  }
</style>
