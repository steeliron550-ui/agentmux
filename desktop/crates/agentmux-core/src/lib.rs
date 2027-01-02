//! Pure Rust core logic for the AgentMux desktop thin client.

pub mod config;

pub use config::{
    allowed_remote_origin, normalize_remote_url, sse_events_url, webview_url, ConfigError,
    DesktopConfig, DEFAULT_REMOTE_URL,
};
