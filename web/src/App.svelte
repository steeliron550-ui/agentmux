<script lang="ts">
  import { onDestroy, onMount } from 'svelte';
  import AuthGate from './lib/components/AuthGate.svelte';
  import DeriveModal from './lib/components/DeriveModal.svelte';
  import SettingsModal from './lib/components/SettingsModal.svelte';
  import TerminalPane from './lib/components/TerminalPane.svelte';
  import TopStatusBar from './lib/components/TopStatusBar.svelte';
  import TreeSidebar from './lib/components/TreeSidebar.svelte';
  import { appStore } from './lib/stores/app.svelte';
  import type { TreeNode } from './lib/types';
  import { isJumpUrgentShortcut } from './lib/utils/terminalKeys';

  let sidebarWidth = $state(310);
  let sidebarCollapsed = $state(false);
  let killConfirmNode = $state<TreeNode | null>(null);
  let killing = $state(false);

  function handleGlobalKeyDown(ev: KeyboardEvent): void {
    if (isJumpUrgentShortcut(ev)) {
      ev.preventDefault();
      void appStore.jumpToNextUrgent();
    }
  }

  async function confirmKill(): Promise<void> {
    if (!killConfirmNode) return;
    killing = true;
    try {
      await appStore.killNode(killConfirmNode);
      killConfirmNode = null;
    } catch (err) {
      appStore.showToast(err instanceof Error ? err.message : '销毁终端失败');
    } finally {
      killing = false;
    }
  }

  onMount(() => {
    window.addEventListener('keydown', handleGlobalKeyDown);
  });

  onDestroy(() => {
    window.removeEventListener('keydown', handleGlobalKeyDown);
    appStore.disconnectSSE();
  });
</script>

<AuthGate>
  <div class="cockpit-shell">
    <TreeSidebar
      width={sidebarWidth}
      collapsed={sidebarCollapsed}
      onToggleCollapse={() => (sidebarCollapsed = !sidebarCollapsed)}
      onResizeWidth={(w) => (sidebarWidth = w)}
    />

    <main class="main-pane">
      <TopStatusBar onRequestKill={(node) => (killConfirmNode = node)} />

      {#if appStore.actionError}
        <div class="error-strip">
          <span>{appStore.actionError}</span>
          <button type="button" onclick={() => (appStore.actionError = '')}>✕</button>
        </div>
      {/if}

      {#if appStore.selectedNode?.kind === 'live' && appStore.selectedTmuxSessionID}
        {#key appStore.selectedTmuxSessionID}
          <TerminalPane tmuxSessionId={appStore.selectedTmuxSessionID} />
        {/key}
      {:else if appStore.selectedNode}
        {@const activeNode = appStore.selectedNode}
        <div class="empty-focus">
          <section class="focus-card" aria-label="当前聚焦会话">
            <div class="focus-badges">
              <span class="focus-pill" class:ghost={activeNode.kind === 'ghost'}>
                {activeNode.kind === 'live' ? '活跃终端' : '历史骨架'}
              </span>
              <span class="focus-state">{activeNode.state}</span>
            </div>
            <h2>{activeNode.title || activeNode.tmux_session_name || activeNode.node_key}</h2>
            <dl class="focus-meta">
              {#if activeNode.project}
                <div><dt>项目</dt><dd>{activeNode.project}</dd></div>
              {/if}
              {#if activeNode.profile_id || activeNode.agent_type}
                <div><dt>Profile</dt><dd>{activeNode.profile_id || activeNode.agent_type}</dd></div>
              {/if}
              {#if activeNode.tmux_session_id}
                <div>
                  <dt>Tmux</dt>
                  <dd><code>{activeNode.tmux_session_name || activeNode.tmux_session_id}</code> ({activeNode.tmux_session_id})</dd>
                </div>
              {/if}
              {#if activeNode.cwd}
                <div><dt>目录</dt><dd><code>{activeNode.cwd}</code></dd></div>
              {/if}
            </dl>
            <div class="focus-actions">
              <button
                type="button"
                class="btn"
                onclick={() => appStore.openDeriveModal(activeNode)}
              >
                续接 / 分叉子会话
              </button>
              <button
                type="button"
                class="btn"
                onclick={() => appStore.openDeriveModal(null)}
              >
                + 新建根会话
              </button>
              <button
                type="button"
                class="btn"
                disabled={appStore.loadingTree}
                onclick={() => void appStore.refreshTree(true)}
              >
                {appStore.loadingTree ? '同步中...' : '刷新状态'}
              </button>
              {#if activeNode.av_session_id}
                <button type="button" class="btn" onclick={() => appStore.openInAgentsView(activeNode)}>
                  在 AgentsView 中打开
                </button>
              {/if}
              {#if activeNode.kind === 'live' && activeNode.tmux_session_id}
                <button
                  type="button"
                  class="btn"
                  onclick={() =>
                    void appStore
                      .collapseNode(activeNode)
                      .catch((err) => appStore.showToast(err instanceof Error ? err.message : '收起会话失败'))}
                >
                  收起会话
                </button>
                <button
                  type="button"
                  class="btn danger"
                  onclick={() => (killConfirmNode = activeNode)}
                >
                  销毁终端
                </button>
              {:else if activeNode.kind === 'ghost' && activeNode.av_session_id && activeNode.raw_cid}
                <button
                  type="button"
                  class="btn"
                  onclick={() =>
                    void appStore
                      .reviveGhostNode(activeNode)
                      .catch((err) => appStore.showToast(err instanceof Error ? err.message : '复活会话失败'))}
                >
                  复活会话
                </button>
              {/if}
            </div>
          </section>
        </div>
      {:else}
        <div class="empty-focus">
          <div class="empty-card">
            <h2>AgentMux 活跃会话驾驶舱</h2>
            <p>
              {appStore.loadingTree
                ? '正在同步活跃 tmux 会话与历史节点...'
                : '当前未聚焦任何会话。创建一个新会话开始工作，或按 Alt+N / Ctrl+Shift+U 跳至待处理会话。'}
            </p>
            <button
              type="button"
              class="create-btn"
              onclick={() => appStore.openDeriveModal(null)}
            >
              + 新建根会话
            </button>
          </div>
        </div>
      {/if}
    </main>
  </div>

  {#if appStore.deriveModalOpen}
    <DeriveModal parent={appStore.deriveParentNode} />
  {/if}

  {#if appStore.settingsModalOpen}
    <SettingsModal />
  {/if}

  {#if killConfirmNode}
    <div
      class="modal-backdrop"
      onclick={() => (killConfirmNode = null)}
      role="presentation"
    >
      <!-- svelte-ignore a11y_click_events_have_key_events -->
      <div
        class="confirm-card"
        onclick={(e) => e.stopPropagation()}
        role="dialog"
        aria-modal="true"
        tabindex="-1"
      >
        <h3>确认销毁终端？</h3>
        <p>
          将执行 <code>tmux kill-session</code> 结束
          <strong>{killConfirmNode.title || killConfirmNode.tmux_session_name}</strong>
          ({killConfirmNode.tmux_session_id})。历史会话记录仍会保留在 AgentsView 中。
        </p>
        <div class="confirm-actions">
          <button
            type="button"
            class="btn"
            onclick={() => (killConfirmNode = null)}
            disabled={killing}
          >
            取消
          </button>
          <button
            type="button"
            class="btn danger"
            onclick={confirmKill}
            disabled={killing}
          >
            {killing ? '销毁中...' : '确认销毁'}
          </button>
        </div>
      </div>
    </div>
  {/if}

  {#if appStore.toastMessage}
    <div class="toast-pill" role="status">{appStore.toastMessage}</div>
  {/if}
</AuthGate>

<style>
  .cockpit-shell {
    display: flex;
    width: 100%;
    height: 100%;
    overflow: hidden;
    background: var(--bg-app);
  }

  .main-pane {
    flex: 1;
    min-width: 0;
    height: 100%;
    display: flex;
    flex-direction: column;
    overflow: hidden;
  }

  .error-strip {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 6px 12px;
    font-size: 12px;
    color: #ff7b72;
    background: rgba(248, 81, 73, 0.14);
    border-bottom: 1px solid rgba(248, 81, 73, 0.35);
  }

  .error-strip button {
    border: none;
    background: transparent;
    color: inherit;
    cursor: pointer;
  }

  .empty-focus {
    flex: 1;
    display: flex;
    align-items: center;
    justify-content: center;
    padding: 24px;
  }

  .focus-card {
    width: 100%;
    max-width: 480px;
    background: var(--bg-panel);
    border: 1px solid var(--border-color);
    border-radius: 14px;
    padding: 24px;
    display: flex;
    flex-direction: column;
    gap: 12px;
  }

  .focus-card h2 {
    margin: 0;
    font-size: 18px;
    word-break: break-word;
  }

  .focus-badges {
    display: flex;
    align-items: center;
    gap: 8px;
    font-size: 12px;
  }

  .focus-pill {
    padding: 2px 8px;
    border-radius: 999px;
    font-weight: 600;
    background: var(--bg-selected);
    color: var(--text-primary);
  }

  .focus-pill.ghost {
    background: var(--bg-chip);
    color: var(--text-muted);
  }

  .focus-state {
    color: var(--text-muted);
    font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
  }

  .focus-meta {
    margin: 0;
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(180px, 1fr));
    gap: 10px 14px;
    font-size: 12.5px;
  }

  .focus-meta dt {
    color: var(--text-muted);
    margin-bottom: 2px;
  }

  .focus-meta dd {
    margin: 0;
    color: var(--text-secondary);
    word-break: break-all;
  }

  .focus-actions {
    display: flex;
    flex-wrap: wrap;
    gap: 8px;
    margin-top: 4px;
  }

  .empty-card {
    max-width: 420px;
    text-align: center;
    background: var(--bg-panel);
    border: 1px solid var(--border-color);
    border-radius: 14px;
    padding: 28px;
  }

  .empty-card h2 {
    margin: 0 0 8px;
    font-size: 18px;
  }

  .empty-card p {
    margin: 0 0 18px;
    font-size: 13px;
    color: var(--text-muted);
    line-height: 1.5;
  }

  .create-btn {
    border: none;
    background: var(--accent);
    color: #fff;
    border-radius: 8px;
    padding: 9px 18px;
    font-size: 13.5px;
    font-weight: 600;
    cursor: pointer;
  }

  .create-btn:disabled,
  .btn:disabled {
    opacity: 0.6;
    cursor: default;
  }

  .btn {
    border: 1px solid var(--border-color);
    background: var(--bg-chip);
    color: var(--text-primary);
    border-radius: 7px;
    padding: 7px 14px;
    font-size: 13px;
    cursor: pointer;
  }

  .btn.danger {
    background: #da3633;
    border-color: #da3633;
    color: #fff;
    font-weight: 600;
  }

  .modal-backdrop {
    position: fixed;
    inset: 0;
    z-index: 250;
    background: rgba(9, 13, 20, 0.72);
    display: flex;
    align-items: center;
    justify-content: center;
    padding: 16px;
  }

  .confirm-card {
    width: 100%;
    max-width: 420px;
    background: var(--bg-panel);
    border: 1px solid var(--border-color);
    border-radius: 12px;
    padding: 20px;
    display: flex;
    flex-direction: column;
    gap: 12px;
  }

  .confirm-card h3 {
    margin: 0;
    font-size: 16px;
  }

  .confirm-card p {
    margin: 0;
    font-size: 13px;
    color: var(--text-secondary);
    line-height: 1.5;
  }

  .confirm-actions {
    display: flex;
    justify-content: flex-end;
    gap: 8px;
    margin-top: 4px;
  }

  .toast-pill {
    position: fixed;
    right: 18px;
    bottom: 18px;
    z-index: 300;
    background: var(--bg-panel);
    border: 1px solid var(--accent);
    color: var(--text-primary);
    font-size: 12.5px;
    padding: 8px 14px;
    border-radius: 8px;
    box-shadow: 0 12px 28px rgba(0, 0, 0, 0.35);
  }
</style>
