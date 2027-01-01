export const TOKEN_STORAGE_KEY = 'agentmux_token';

export class ApiError extends Error {
  readonly status: number;
  readonly body: string;

  constructor(status: number, message: string, body = '') {
    super(message);
    this.name = 'ApiError';
    this.status = status;
    this.body = body;
  }
}

let unauthorizedHandler: (() => void) | null = null;
let memoryToken = '';

export function setUnauthorizedHandler(handler: (() => void) | null): void {
  unauthorizedHandler = handler;
}

export function getStoredToken(): string {
  try {
    if (typeof localStorage !== 'undefined' && typeof localStorage.getItem === 'function') {
      const val = localStorage.getItem(TOKEN_STORAGE_KEY);
      if (val !== null) {
        memoryToken = val;
        return val;
      }
    }
  } catch {
    // ignore storage errors
  }
  return memoryToken;
}

export function setStoredToken(token: string): void {
  memoryToken = token;
  try {
    if (typeof localStorage !== 'undefined') {
      if (token && typeof localStorage.setItem === 'function') {
        localStorage.setItem(TOKEN_STORAGE_KEY, token);
      } else if (!token && typeof localStorage.removeItem === 'function') {
        localStorage.removeItem(TOKEN_STORAGE_KEY);
      }
    }
  } catch {
    // ignore storage errors
  }
}

export function clearStoredToken(): void {
  setStoredToken('');
}

export function buildWsUrl(
  tmuxSessionId: string,
  token: string,
  cols: number,
  rows: number,
  baseHref: string = typeof window !== 'undefined' ? window.location.href : 'http://127.0.0.1:22180/',
): string {
  const url = new URL('./ws/pty/' + encodeURIComponent(tmuxSessionId), baseHref);
  url.protocol = url.protocol === 'https:' ? 'wss:' : 'ws:';
  url.searchParams.set('token', token);
  url.searchParams.set('cols', String(Math.max(10, Math.floor(cols))));
  url.searchParams.set('rows', String(Math.max(5, Math.floor(rows))));
  return url.toString();
}

export function buildEventsUrl(
  token: string,
  baseHref: string = typeof window !== 'undefined' ? window.location.href : 'http://127.0.0.1:22180/',
): string {
  const url = new URL('./api/events', baseHref);
  url.searchParams.set('token', token);
  return url.toString();
}
