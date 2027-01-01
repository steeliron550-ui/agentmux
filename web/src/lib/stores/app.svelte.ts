import { fetchPreferences } from '../api';
import type {
  AgentTypeFilter,
  Preferences,
  Profile,
  ProjectInfo,
  TreeNode,
  TreeResponse,
  WsConnectionStatus,
} from '../types';

export const DEFAULT_PREFERENCES: Preferences = {
  launch_mode: 'direct',
  profile_strategy: 'inherit',
  default_profile: 'agy',
  inject_parent_context: true,
  context_prompt_template: '前序会话 ID: {{parent_cid}}，请结合该会话上下文继续后续任务：',
  theme: 'dark',
  font_size: 14,
  notify_on_waiting: true,
  notify_on_done: true,
};

export const DEFAULT_PROFILES: Profile[] = [
  { id: 'agy', label: 'agy', color: '#1565C0' },
  { id: 'agy2', label: 'agy2', color: '#E65100' },
  { id: 'agy3', label: 'agy3', color: '#8E24AA' },
  { id: 'agy4', label: 'agy4', color: '#00838F' },
];

export function matchesNodeFilter(
  node: TreeNode,
  typeFilter: AgentTypeFilter,
  projectFilter: string,
): boolean {
  if (typeFilter === 'agy' && node.agent_type !== 'agy') return false;
  if (typeFilter === 'claude' && node.agent_type !== 'claude') return false;
  if (typeFilter === 'other' && (node.agent_type === 'agy' || node.agent_type === 'claude')) {
    return false;
  }
  if (projectFilter && node.project !== projectFilter) return false;
  return true;
}

/**
 * Filters the active projection tree while preserving full skeleton ancestor chains
 * above every matching live node.
 */
export function filterTreeNodes(
  nodes: TreeNode[],
  typeFilter: AgentTypeFilter,
  projectFilter: string,
): TreeNode[] {
  if (typeFilter === 'all' && !projectFilter) {
    return nodes;
  }
  const out: TreeNode[] = [];
  for (const node of nodes) {
    const filteredChildren = filterTreeNodes(node.children ?? [], typeFilter, projectFilter);
    const selfLiveMatch = node.kind === 'live' && matchesNodeFilter(node, typeFilter, projectFilter);
    if (selfLiveMatch || filteredChildren.length > 0) {
      out.push({
        ...node,
        children: filteredChildren,
      });
    }
  }
  return out;
}

export function flattenTree(nodes: TreeNode[]): TreeNode[] {
  const result: TreeNode[] = [];
  const walk = (list: TreeNode[]) => {
    for (const node of list) {
      result.push(node);
      if (node.children?.length) {
        walk(node.children);
      }
    }
  };
  walk(nodes);
  return result;
}

export function findNodeInTree(
  nodes: TreeNode[],
  predicate: (node: TreeNode) => boolean,
): TreeNode | null {
  for (const node of nodes) {
    if (predicate(node)) return node;
    if (node.children?.length) {
      const found = findNodeInTree(node.children, predicate);
      if (found) return found;
    }
  }
  return null;
}

export function findNodePath(
  nodes: TreeNode[],
  predicate: (node: TreeNode) => boolean,
): TreeNode[] {
  for (const node of nodes) {
    if (predicate(node)) {
      return [node];
    }
    if (node.children?.length) {
      const sub = findNodePath(node.children, predicate);
      if (sub.length > 0) {
        return [node, ...sub];
      }
    }
  }
  return [];
}

export function countUnreadNodes(nodes: TreeNode[]): number {
  let count = 0;
  for (const node of flattenTree(nodes)) {
    if (node.kind === 'live' && (node.state === 'waiting_input' || node.unread_done || node.state === 'done')) {
      count += 1;
    }
  }
  return count;
}

/**
 * Selects the highest-priority pending live node (`waiting_input` > `done`),
 * cycling past `currentNodeKey` / `currentTmuxSessionID` if multiple share priority.
 */
export function pickNextUrgentNode(
  roots: TreeNode[],
  currentNodeKey: string,
  currentTmuxSessionID = '',
): TreeNode | null {
  const flat = flattenTree(roots).filter((n) => n.kind === 'live');
  const waiting = flat.filter((n) => n.state === 'waiting_input');
  const done = flat.filter((n) => n.state === 'done' || n.unread_done);
  const candidates = waiting.length > 0 ? waiting : done;
  if (candidates.length === 0) return null;

  const currentIdx = candidates.findIndex(
    (n) =>
      (currentTmuxSessionID && n.tmux_session_id === currentTmuxSessionID) ||
      (currentNodeKey && n.node_key === currentNodeKey),
  );
  if (currentIdx === -1 || candidates.length === 1) {
    return candidates[0];
  }
  return candidates[(currentIdx + 1) % candidates.length];
}

/**
 * Resolves the active node across tree updates while keeping PTY identity stable
 * when a node's `node_key` upgrades from `tmux:...` to `av:...`.
 */
export function resolveSelectedNode(
  tree: TreeResponse,
  selectedTmuxSessionID: string,
  selectedNodeKey: string,
): TreeNode | null {
  if (selectedTmuxSessionID) {
    const byTmux = findNodeInTree(
      tree.roots,
      (n) => n.kind === 'live' && n.tmux_session_id === selectedTmuxSessionID,
    );
    if (byTmux) return byTmux;
  }
  if (selectedNodeKey) {
    const byKey = findNodeInTree(tree.roots, (n) => n.node_key === selectedNodeKey);
    if (byKey) return byKey;
  }
  return null;
}

export function clearDoneOnNodeInTree(
  tree: TreeResponse,
  nodeKey: string,
  tmuxSessionID: string,
): TreeResponse {
  const clearList = (nodes: TreeNode[]): TreeNode[] =>
    nodes.map((node) => {
      const isMatch =
        (tmuxSessionID && node.tmux_session_id === tmuxSessionID) ||
        (nodeKey && node.node_key === nodeKey);
      const children = node.children?.length ? clearList(node.children) : [];
      if (isMatch && (node.state === 'done' || node.unread_done)) {
        return {
          ...node,
          state: node.state === 'done' ? 'idle' : node.state,
          unread_done: false,
          children,
        };
      }
      return children !== node.children ? { ...node, children } : node;
    });

  const roots = clearList(tree.roots);
  return {
    ...tree,
    roots,
    unread_count: countUnreadNodes(roots),
  };
}

function createClientId(): string {
  try {
    const existing = sessionStorage.getItem('agentmux_client_id');
    if (existing) return existing;
    const id =
      typeof crypto !== 'undefined' && typeof crypto.randomUUID === 'function'
        ? crypto.randomUUID()
        : `web-${Math.random().toString(36).slice(2, 10)}`;
    sessionStorage.setItem('agentmux_client_id', id);
    return id;
  } catch {
    return `web-${Math.random().toString(36).slice(2, 10)}`;
  }
}

export class AppStore {
  tree = $state<TreeResponse>({
    roots: [],
    collapsed: [],
    unread_count: 0,
    projects: [],
    synced_at: '',
  });
  preferences = $state<Preferences>({ ...DEFAULT_PREFERENCES });
  profiles = $state<Profile[]>([...DEFAULT_PROFILES]);
  configuredProjects = $state<ProjectInfo[]>([]);
  agentsviewPublicUrl = $state<string>('https://av.whrpc');

  typeFilter = $state<AgentTypeFilter>('all');
  projectFilter = $state<string>('');
  selectedNodeKey = $state<string>('');
  selectedTmuxSessionID = $state<string>('');
  wsStatus = $state<WsConnectionStatus>('disconnected');
  sseConnected = $state<boolean>(false);
  loadingTree = $state<boolean>(false);
  actionError = $state<string>('');
  toastMessage = $state<string>('');

  // Pending focus target from URL (?focus= / #focus=) or Tauri notification click
  pendingFocusTarget = $state<string>('');

  readonly clientId = createClientId();
  private toastTimer: ReturnType<typeof setTimeout> | null = null;

  filteredRoots = $derived.by(() =>
    filterTreeNodes(this.tree.roots, this.typeFilter, this.projectFilter),
  );

  filteredCollapsed = $derived.by(() => {
    if (this.typeFilter === 'all' && !this.projectFilter) return this.tree.collapsed;
    return this.tree.collapsed.filter((n) =>
      matchesNodeFilter(n, this.typeFilter, this.projectFilter),
    );
  });

  selectedNode = $derived.by(() =>
    resolveSelectedNode(this.tree, this.selectedTmuxSessionID, this.selectedNodeKey),
  );

  breadcrumbs = $derived.by(() => {
    if (!this.selectedTmuxSessionID && !this.selectedNodeKey) return [] as TreeNode[];
    return findNodePath(
      this.tree.roots,
      (n) =>
        (this.selectedTmuxSessionID &&
          n.kind === 'live' &&
          n.tmux_session_id === this.selectedTmuxSessionID) ||
        (Boolean(this.selectedNodeKey) && n.node_key === this.selectedNodeKey),
    );
  });

  allProjects = $derived.by(() => {
    const names = new Set<string>();
    for (const p of this.configuredProjects) {
      if (p.name) names.add(p.name);
    }
    for (const p of this.tree.projects ?? []) {
      if (p) names.add(p);
    }
    for (const n of flattenTree(this.tree.roots)) {
      if (n.project) names.add(n.project);
    }
    for (const n of this.tree.collapsed ?? []) {
      if (n.project) names.add(n.project);
    }
    return Array.from(names).sort((a, b) => a.localeCompare(b));
  });

  showToast(msg: string, durationMs = 3500): void {
    this.toastMessage = msg;
    if (this.toastTimer) clearTimeout(this.toastTimer);
    this.toastTimer = setTimeout(() => {
      this.toastMessage = '';
    }, durationMs);
  }

  applyThemeToDocument(): void {
    if (typeof document === 'undefined') return;
    document.documentElement.dataset.theme = this.preferences.theme || 'dark';
  }

  async loadPreferences(): Promise<void> {
    try {
      const res = await fetchPreferences();
      if (res.preferences) {
        this.preferences = { ...DEFAULT_PREFERENCES, ...res.preferences };
      }
      if (res.profiles?.length) {
        this.profiles = res.profiles;
      }
      if (res.projects) {
        this.configuredProjects = res.projects.map((p) =>
          typeof p === 'string' ? { name: p } : p,
        );
      }
      if (res.agentsview_public_url) {
        this.agentsviewPublicUrl = res.agentsview_public_url.replace(/\/+$/, '');
      }
      this.applyThemeToDocument();
    } catch (err) {
      this.actionError = err instanceof Error ? err.message : '加载设置失败';
    }
  }
}

export const appStore = new AppStore();
