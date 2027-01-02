export interface KeyLikeEvent {
  type?: string;
  key: string;
  code?: string;
  ctrlKey: boolean;
  shiftKey: boolean;
  altKey: boolean;
  metaKey: boolean;
}

export const CSI_U_SHIFT_ENTER = '\x1b[13;2u';
export const CTRL_C_SEQ = '\x03';

/**
 * Detects Shift+Enter (without Ctrl/Alt/Meta) so xterm can forward CSI u `\x1b[13;2u`.
 */
export function isShiftEnter(ev: KeyLikeEvent): boolean {
  return (
    ev.key === 'Enter' &&
    ev.shiftKey &&
    !ev.ctrlKey &&
    !ev.altKey &&
    !ev.metaKey
  );
}

/**
 * Browser/WebView2 shortcuts that must be swallowed from browser default handling
 * and passed directly to the terminal (tmux / shell / CLI).
 */
export function isTerminalPassthroughShortcut(ev: KeyLikeEvent): boolean {
  if (ev.metaKey || ev.altKey) return false;
  if (!ev.ctrlKey) return false;
  const k = ev.key.toLowerCase();
  if (k === 'w' || k === 't' || k === 'n' || k === 'tab') {
    return true;
  }
  return false;
}

/**
 * Global cockpit shortcut to jump to the highest-priority pending node (`waiting_input` > `done`).
 * Matches Alt+N or Ctrl+Shift+U.
 */
export function isJumpUrgentShortcut(ev: KeyLikeEvent): boolean {
  const k = ev.key.toLowerCase();
  if (ev.altKey && !ev.ctrlKey && !ev.metaKey && !ev.shiftKey && k === 'n') {
    return true;
  }
  if (ev.ctrlKey && ev.shiftKey && !ev.altKey && !ev.metaKey && k === 'u') {
    return true;
  }
  return false;
}

export type CtrlCDecision =
  | { action: 'copy'; text: string }
  | { action: 'sigint'; sequence: string }
  | { action: 'ignore' };

/**
 * Smart Ctrl+C decision:
 * - Ctrl+C (without Shift/Alt/Meta) with active selection -> copy selection & clear.
 * - Ctrl+C without selection -> send `\x03` (SIGINT) to PTY.
 * - Ctrl+Shift+C -> copy if selection exists, otherwise ignore (do not send SIGINT).
 */
export function decideCtrlC(ev: KeyLikeEvent, hasSelection: boolean, selectionText: string): CtrlCDecision {
  if (!ev.ctrlKey || ev.altKey || ev.metaKey || ev.key.toLowerCase() !== 'c') {
    return { action: 'ignore' };
  }
  if (ev.shiftKey) {
    return hasSelection && selectionText ? { action: 'copy', text: selectionText } : { action: 'ignore' };
  }
  if (hasSelection && selectionText) {
    return { action: 'copy', text: selectionText };
  }
  return { action: 'sigint', sequence: CTRL_C_SEQ };
}

export function isCtrlV(ev: KeyLikeEvent): boolean {
  return ev.ctrlKey && !ev.altKey && !ev.metaKey && ev.key.toLowerCase() === 'v';
}
