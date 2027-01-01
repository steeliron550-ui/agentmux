export type NodeKind = 'live' | 'ghost';

export type NodeState =
  | 'working'
  | 'waiting_input'
  | 'done'
  | 'idle'
  | 'shell'
  | 'other'
  | 'ghost';

export type AgentTypeFilter = 'all' | 'agy' | 'claude' | 'other';

export interface TreeNode {
  node_key: string;
  kind: NodeKind;
  agent_type: string;
  profile_id: string;
  profile_color: string;
  title: string;
  project: string;
  project_color: string;
  cwd: string;
  av_session_id?: string;
  raw_cid?: string;
  tmux_session_id?: string;
  tmux_session_name?: string;
  agent_pane_id?: string;
  tmux_created_at?: number;
  tmux_attached?: boolean;
  collapsed?: boolean;
  parent_node_key?: string;
  pending_sync?: boolean;
  pending_status?: 'pending' | 'failed' | '';
  state: NodeState;
  state_detail?: string;
  unread_done: boolean;
  started_at?: string;
  ended_at?: string;
  message_count?: number;
  children: TreeNode[];
}

export interface TreeResponse {
  roots: TreeNode[];
  collapsed: TreeNode[];
  unread_count: number;
  projects: string[];
  synced_at: string;
}

export interface Profile {
  id: string;
  label: string;
  color: string;
}

export interface ProjectInfo {
  name: string;
  path?: string;
  color?: string;
}

export interface Preferences {
  launch_mode: 'direct' | 'shell';
  profile_strategy: 'inherit' | 'fixed';
  default_profile: string;
  inject_parent_context: boolean;
  context_prompt_template: string;
  theme: 'light' | 'dark';
  font_size: number;
  notify_on_waiting: boolean;
  notify_on_done: boolean;
}

export interface PreferencesResponse {
  preferences: Preferences;
  profiles: Profile[];
  projects: Array<ProjectInfo | string>;
  agentsview_public_url?: string;
}
