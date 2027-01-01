import type {
  AgentTypeFilter,
  Preferences,
  Profile,
  TreeNode,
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
