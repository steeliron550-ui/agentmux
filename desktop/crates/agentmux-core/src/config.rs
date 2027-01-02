use serde::{Deserialize, Serialize};
use std::fs;
use std::path::{Path, PathBuf};
use thiserror::Error;
use url::Url;

pub const DEFAULT_REMOTE_URL: &str = "https://av.whrpc/term/";

#[derive(Debug, Error)]
pub enum ConfigError {
    #[error("could not determine user config directory")]
    NoConfigDir,
    #[error("invalid remote_url: {0}")]
    InvalidUrl(String),
    #[error("I/O error: {0}")]
    Io(#[from] std::io::Error),
    #[error("TOML parse error: {0}")]
    TomlDe(#[from] toml::de::Error),
    #[error("TOML serialize error: {0}")]
    TomlSer(#[from] toml::ser::Error),
}

#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
#[serde(default)]
pub struct DesktopConfig {
    pub remote_url: String,
    pub auth_token: String,
    pub ca_cert_path: Option<String>,
    pub notify_on_waiting: bool,
    pub notify_on_done: bool,
    pub flash_taskbar: bool,
    pub close_to_tray: bool,
}

impl Default for DesktopConfig {
    fn default() -> Self {
        Self {
            remote_url: DEFAULT_REMOTE_URL.to_string(),
            auth_token: String::new(),
            ca_cert_path: None,
            notify_on_waiting: true,
            notify_on_done: true,
            flash_taskbar: true,
            close_to_tray: true,
        }
    }
}

impl DesktopConfig {
    pub fn normalized(mut self) -> Result<Self, ConfigError> {
        self.remote_url = normalize_remote_url(&self.remote_url)?;
        self.auth_token = self.auth_token.trim().to_string();
        self.ca_cert_path = self
            .ca_cert_path
            .map(|p| p.trim().to_string())
            .filter(|p| !p.is_empty());
        Ok(self)
    }

    pub fn webview_url(&self) -> Result<Url, ConfigError> {
        webview_url(&self.remote_url)
    }

    pub fn sse_events_url(&self, include_token_query: bool) -> Result<Url, ConfigError> {
        let token = if include_token_query {
            Some(self.auth_token.as_str())
        } else {
            None
        };
        sse_events_url(&self.remote_url, token)
    }

    pub fn allowed_origin(&self) -> Result<String, ConfigError> {
        allowed_remote_origin(&self.remote_url)
    }
}

pub fn config_file_path() -> Result<PathBuf, ConfigError> {
    let dir = dirs::config_dir().ok_or(ConfigError::NoConfigDir)?;
    Ok(dir.join("agentmux").join("desktop.toml"))
}

pub fn load() -> Result<DesktopConfig, ConfigError> {
    let path = config_file_path()?;
    load_from_path(&path)
}

pub fn save(cfg: &DesktopConfig) -> Result<(), ConfigError> {
    let path = config_file_path()?;
    save_to_path(&path, cfg)
}

pub fn load_from_path(path: &Path) -> Result<DesktopConfig, ConfigError> {
    if !path.exists() {
        return Ok(DesktopConfig::default());
    }
    let raw = fs::read_to_string(path)?;
    let parsed: DesktopConfig = toml::from_str(&raw)?;
    parsed.normalized()
}

pub fn save_to_path(path: &Path, cfg: &DesktopConfig) -> Result<(), ConfigError> {
    let normalized = cfg.clone().normalized()?;
    if let Some(parent) = path.parent() {
        fs::create_dir_all(parent)?;
    }
    let serialized = toml::to_string_pretty(&normalized)?;
    fs::write(path, serialized)?;
    #[cfg(unix)]
    {
        use std::os::unix::fs::PermissionsExt;
        let perms = fs::Permissions::from_mode(0o600);
        fs::set_permissions(path, perms)?;
    }
    Ok(())
}

/// Normalize `remote_url` so it is a valid http/https URL ending with `/`,
/// stripping any stray query/fragment and never doubling path segments like `/term`.
pub fn normalize_remote_url(raw: &str) -> Result<String, ConfigError> {
    let trimmed = raw.trim();
    let candidate = if trimmed.is_empty() {
        DEFAULT_REMOTE_URL
    } else {
        trimmed
    };

    let mut url =
        Url::parse(candidate).map_err(|e| ConfigError::InvalidUrl(format!("{candidate}: {e}")))?;

    match url.scheme() {
        "http" | "https" => {}
        other => {
            return Err(ConfigError::InvalidUrl(format!(
                "unsupported scheme '{other}'"
            )));
        }
    }

    if url.host_str().is_none() {
        return Err(ConfigError::InvalidUrl("missing host".to_string()));
    }

    url.set_query(None);
    url.set_fragment(None);

    let mut path = url.path().to_string();
    if path.is_empty() {
        path = "/".to_string();
    } else if !path.ends_with('/') {
        path.push('/');
    }
    url.set_path(&path);

    Ok(url.into())
}

pub fn webview_url(remote_url: &str) -> Result<Url, ConfigError> {
    let norm = normalize_remote_url(remote_url)?;
    Url::parse(&norm).map_err(|e| ConfigError::InvalidUrl(e.to_string()))
}

pub fn sse_events_url(remote_url: &str, token: Option<&str>) -> Result<Url, ConfigError> {
    let base = webview_url(remote_url)?;
    let mut events_url = base
        .join("api/events")
        .map_err(|e| ConfigError::InvalidUrl(e.to_string()))?;

    if let Some(t) = token.map(str::trim).filter(|t| !t.is_empty()) {
        events_url.query_pairs_mut().append_pair("token", t);
    }

    Ok(events_url)
}

pub fn allowed_remote_origin(remote_url: &str) -> Result<String, ConfigError> {
    let url = webview_url(remote_url)?;
    let host = url
        .host_str()
        .ok_or_else(|| ConfigError::InvalidUrl("missing host".to_string()))?;
    match url.port() {
        Some(port) => Ok(format!("{}://{}:{port}/*", url.scheme(), host)),
        None => Ok(format!("{}://{}/*", url.scheme(), host)),
    }
}
