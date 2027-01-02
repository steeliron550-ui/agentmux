use agentmux_core::DesktopConfig;
use std::sync::RwLock;
use tauri::{AppHandle, Manager, WebviewUrl, WebviewWindowBuilder};

struct AppState {
    config: RwLock<DesktopConfig>,
}

fn build_init_script(token: &str) -> String {
    let token_json = serde_json::to_string(token).unwrap_or_else(|_| "\"\"".to_string());
    format!(
        r#"(function() {{
  try {{
    var tok = {token_json};
    if (tok && tok.length > 0) {{
      localStorage.setItem('agentmux_token', tok);
    }}
  }} catch (_) {{}}

  window.__agentmuxFocusNode = function(nodeKey) {{
    try {{
      if (typeof nodeKey === 'string' && nodeKey.length > 0) {{
        window.location.hash = 'focus=' + encodeURIComponent(nodeKey);
        window.dispatchEvent(new CustomEvent('agentmux:focus-node', {{
          detail: {{ node_key: nodeKey }}
        }}));
      }}
    }} catch (_) {{}}
  }};

  window.addEventListener('keydown', function(e) {{
    if (!e) return;
    var key = (e.key || '').toLowerCase();
    var ctrl = e.ctrlKey && !e.metaKey;
    if (ctrl && !e.altKey && (key === 'w' || key === 't' || key === 'n' || key === 'tab')) {{
      e.preventDefault();
      return;
    }}
    if (ctrl && e.shiftKey && !e.altKey && key === 'u') {{
      e.preventDefault();
      return;
    }}
    if (e.altKey && !ctrl && !e.metaKey && key === 'n') {{
      e.preventDefault();
      return;
    }}
  }}, {{ capture: true }});
}})();"#
    )
}

fn ensure_main_window(app: &AppHandle, cfg: &DesktopConfig, recreate: bool) -> Result<(), String> {
    if recreate {
        if let Some(existing) = app.get_webview_window("main") {
            let _ = existing.destroy();
        }
    } else if let Some(existing) = app.get_webview_window("main") {
        let _ = existing.show();
        let _ = existing.unminimize();
        let _ = existing.set_focus();
        return Ok(());
    }

    let url = cfg.webview_url().map_err(|e| e.to_string())?;
    let init_script = build_init_script(&cfg.auth_token);

    let win = WebviewWindowBuilder::new(app, "main", WebviewUrl::External(url))
        .title("AgentMux")
        .inner_size(1360.0, 860.0)
        .min_inner_size(900.0, 600.0)
        .center()
        .initialization_script(&init_script)
        .build()
        .map_err(|e| e.to_string())?;

    let _ = win.show();
    let _ = win.set_focus();
    Ok(())
}

pub fn run() {
    let initial_config = agentmux_core::config::load().unwrap_or_default();

    tauri::Builder::default()
        .manage(AppState {
            config: RwLock::new(initial_config),
        })
        .setup(|app| {
            let handle = app.handle().clone();
            let cfg = app
                .state::<AppState>()
                .config
                .read()
                .map(|guard| guard.clone())
                .unwrap_or_default();

            ensure_main_window(&handle, &cfg, false)
                .map_err(|e| std::io::Error::new(std::io::ErrorKind::Other, e))?;

            Ok(())
        })
        .run(tauri::generate_context!())
        .expect("error while running AgentMux desktop client");
}
