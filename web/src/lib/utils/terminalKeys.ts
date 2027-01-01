export interface KeyLikeEvent {
  type?: string;
  key: string;
  code?: string;
  ctrlKey: boolean;
  shiftKey: boolean;
  altKey: boolean;
  metaKey: boolean;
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
