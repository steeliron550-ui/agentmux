//! Pure Rust core logic for the AgentMux desktop thin client.

pub mod config;
pub mod sse;

pub use config::{
    allowed_remote_origin, normalize_remote_url, sse_events_url, webview_url, ConfigError,
    DesktopConfig, DEFAULT_REMOTE_URL,
};
pub use sse::{parse_state_changed, ReconnectBackoff, SseFrame, SseParser, StateChangedEvent};
