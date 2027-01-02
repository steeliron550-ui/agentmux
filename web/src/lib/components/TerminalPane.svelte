<script lang="ts">
  import { onDestroy, onMount } from 'svelte';
  import { Terminal, type ITheme } from '@xterm/xterm';
  import { FitAddon } from '@xterm/addon-fit';
  import { Unicode11Addon } from '@xterm/addon-unicode11';
  import { ClipboardAddon } from '@xterm/addon-clipboard';
  import { WebglAddon } from '@xterm/addon-webgl';
  import '@xterm/xterm/css/xterm.css';

  import { appStore } from '../stores/app.svelte';

  let containerEl: HTMLDivElement | undefined = $state();
  let term: Terminal | null = null;
  let fitAddon: FitAddon | null = null;
  let webglAddon: WebglAddon | null = null;
  let resizeObserver: ResizeObserver | null = null;
  let resizeTimer: ReturnType<typeof setTimeout> | null = null;

  const DARK_THEME: ITheme = {
    background: '#0d1117',
    foreground: '#e6edf3',
    cursor: '#58a6ff',
    cursorAccent: '#0d1117',
    selectionBackground: 'rgba(88, 166, 255, 0.32)',
    black: '#484f58',
    red: '#ff7b72',
    green: '#3fb950',
    yellow: '#d29922',
    blue: '#58a6ff',
    magenta: '#bc8cff',
    cyan: '#39c5cf',
    white: '#b1bac4',
    brightBlack: '#6e7681',
    brightRed: '#ffa198',
    brightGreen: '#56d364',
    brightYellow: '#e3b341',
    brightBlue: '#79c0ff',
    brightMagenta: '#d2a8ff',
    brightCyan: '#56d4dd',
    brightWhite: '#f0f6fc',
  };

  const LIGHT_THEME: ITheme = {
    background: '#ffffff',
    foreground: '#1f2328',
    cursor: '#0969da',
    cursorAccent: '#ffffff',
    selectionBackground: 'rgba(9, 105, 218, 0.22)',
    black: '#24292f',
    red: '#cf222e',
    green: '#116329',
    yellow: '#4d2d00',
    blue: '#0969da',
    magenta: '#8250df',
    cyan: '#1b7c83',
    white: '#6e7781',
    brightBlack: '#57606a',
    brightRed: '#a40e26',
    brightGreen: '#1a7f37',
    brightYellow: '#633c01',
    brightBlue: '#218bff',
    brightMagenta: '#a475f9',
    brightCyan: '#3192aa',
    brightWhite: '#8c959f',
  };

  function getTheme(mode: 'light' | 'dark'): ITheme {
    return mode === 'light' ? LIGHT_THEME : DARK_THEME;
  }

  function fitAndResize(): void {
    if (!term || !fitAddon) return;
    try {
      fitAddon.fit();
    } catch {
      // ignore fit errors during teardown
    }
  }

  function scheduleResize(): void {
    if (resizeTimer) clearTimeout(resizeTimer);
    resizeTimer = setTimeout(() => {
      fitAndResize();
    }, 50);
  }

  onMount(() => {
    if (!containerEl) return;

    const terminal = new Terminal({
      fontSize: appStore.preferences.font_size || 14,
      fontFamily:
        "'JetBrains Mono', 'Cascadia Mono', 'Fira Code', 'Sarasa Mono SC', ui-monospace, SFMono-Regular, Menlo, Consolas, monospace",
      theme: getTheme(appStore.preferences.theme || 'dark'),
      cursorBlink: true,
      allowProposedApi: true,
      scrollback: 5000,
      macOptionIsMeta: true,
    });
    term = terminal;

    const fit = new FitAddon();
    fitAddon = fit;
    terminal.loadAddon(fit);

    const unicode11 = new Unicode11Addon();
    terminal.loadAddon(unicode11);
    terminal.unicode.activeVersion = '11';

    const clipboardAddon = new ClipboardAddon();
    terminal.loadAddon(clipboardAddon);

    terminal.open(containerEl);

    try {
      const webgl = new WebglAddon();
      webgl.onContextLoss(() => {
        try {
          webgl.dispose();
        } catch {
          // ignore
        }
        webglAddon = null;
      });
      terminal.loadAddon(webgl);
      webglAddon = webgl;
    } catch {
      // Graceful fallback to default canvas/DOM renderer
      webglAddon = null;
    }

    fit.fit();
    resizeObserver = new ResizeObserver(() => {
      scheduleResize();
    });
    resizeObserver.observe(containerEl);
  });

  $effect(() => {
    const fontSize = appStore.preferences.font_size || 14;
    const themeMode = appStore.preferences.theme || 'dark';
    if (term) {
      let changed = false;
      if (term.options.fontSize !== fontSize) {
        term.options.fontSize = fontSize;
        changed = true;
      }
      term.options.theme = getTheme(themeMode);
      if (changed) {
        scheduleResize();
      }
    }
  });

  onDestroy(() => {
    if (resizeTimer) clearTimeout(resizeTimer);
    resizeObserver?.disconnect();
    try {
      webglAddon?.dispose();
    } catch {
      // ignore
    }
    term?.dispose();
    term = null;
  });
</script>

<div class="terminal-outer">
  <div
    class="terminal-container"
    bind:this={containerEl}
    onclick={() => term?.focus()}
    role="presentation"
  ></div>
</div>

<style>
  .terminal-outer {
    position: relative;
    flex: 1;
    min-height: 0;
    width: 100%;
    background: var(--bg-terminal);
    padding: 6px 8px;
    box-sizing: border-box;
    display: flex;
  }

  .terminal-container {
    flex: 1;
    min-width: 0;
    min-height: 0;
    overflow: hidden;
  }

  .terminal-container :global(.xterm) {
    height: 100%;
  }
</style>
