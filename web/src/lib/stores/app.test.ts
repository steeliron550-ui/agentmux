import { describe, expect, it } from 'vitest';
import type { TreeNode } from '../types';
import { filterTreeNodes } from './app.svelte';

function makeNode(overrides: Partial<TreeNode>): TreeNode {
  return {
    node_key: 'tmux:$1:100',
    kind: 'live',
    agent_type: 'agy',
    profile_id: 'agy',
    profile_color: '#1565C0',
    title: 'session',
    project: 'agentmux',
    project_color: '#1565C0',
    cwd: '/tmp/work',
    state: 'idle',
    unread_done: false,
    children: [],
    ...overrides,
  };
}

describe('tree filtering and projection', () => {
  it('preserves full skeleton ancestors when filtering by type and project', () => {
    const grandChildAgy = makeNode({
      node_key: 'av:antigravity-cli:child-1',
      kind: 'live',
      agent_type: 'agy',
      project: 'alpha',
      tmux_session_id: '$10',
      title: 'agy-alpha',
    });
    const ghostParent = makeNode({
      node_key: 'av:antigravity-cli:parent-ghost',
      kind: 'ghost',
      agent_type: 'agy',
      project: 'alpha',
      state: 'ghost',
      children: [grandChildAgy],
    });
    const ghostRoot = makeNode({
      node_key: 'av:antigravity-cli:root-ghost',
      kind: 'ghost',
      agent_type: 'agy',
      project: '',
      state: 'ghost',
      children: [ghostParent],
    });
    const claudeOther = makeNode({
      node_key: 'tmux:$11:100',
      kind: 'live',
      agent_type: 'claude',
      project: 'beta',
      tmux_session_id: '$11',
      title: 'claude-beta',
    });
    const shellAlpha = makeNode({
      node_key: 'tmux:$12:100',
      kind: 'live',
      agent_type: 'shell',
      project: 'alpha',
      tmux_session_id: '$12',
      title: 'zsh-alpha',
    });

    const roots = [ghostRoot, claudeOther, shellAlpha];

    const onlyAgy = filterTreeNodes(roots, 'agy', '');
    expect(onlyAgy).toHaveLength(1);
    expect(onlyAgy[0].node_key).toBe('av:antigravity-cli:root-ghost');
    expect(onlyAgy[0].children[0].children[0].node_key).toBe('av:antigravity-cli:child-1');

    const onlyClaude = filterTreeNodes(roots, 'claude', '');
    expect(onlyClaude.map((n) => n.node_key)).toEqual(['tmux:$11:100']);

    const onlyAlpha = filterTreeNodes(roots, 'all', 'alpha');
    expect(onlyAlpha.map((n) => n.node_key)).toEqual([
      'av:antigravity-cli:root-ghost',
      'tmux:$12:100',
    ]);
  });
});
