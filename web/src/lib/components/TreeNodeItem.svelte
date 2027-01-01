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

    <span class="node-title" title={node.title || node.tmux_session_name || node.node_key}>
      {node.title || node.tmux_session_name || node.node_key}
    </span>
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

  .node-title {
    flex: 1;
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    font-weight: 500;
  }
</style>
