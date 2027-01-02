use crate::config::DesktopConfig;
use crate::sse::StateChangedEvent;
use std::collections::{HashSet, VecDeque};

const MAX_DEDUP_ENTRIES: usize = 512;

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct NotificationAction {
    pub node_key: String,
    pub title: String,
    pub body: String,
    pub state: String,
    pub flash_taskbar: bool,
    pub show_toast: bool,
}

#[derive(Debug, Default)]
pub struct NotificationRouter {
    seen_order: VecDeque<String>,
    seen_set: HashSet<String>,
}

impl NotificationRouter {
    pub fn new() -> Self {
        Self::default()
    }

    pub fn evaluate(
        &mut self,
        event: &StateChangedEvent,
        config: &DesktopConfig,
        window_focused_and_active: bool,
    ) -> Option<NotificationAction> {
        if !event.should_notify {
            return None;
        }

        let state_enabled = match event.state.as_str() {
            "waiting_input" => config.notify_on_waiting,
            "done" => config.notify_on_done,
            _ => false,
        };
        if !state_enabled {
            return None;
        }

        if window_focused_and_active {
            return None;
        }

        let dedup_key = format!("{}|{}|{}", event.node_key, event.timestamp, event.state);
        if !event.timestamp.is_empty() && self.seen_set.contains(&dedup_key) {
            return None;
        }
        if !event.timestamp.is_empty() {
            self.record_seen(dedup_key);
        }

        let display_name = if !event.title.trim().is_empty() {
            event.title.trim()
        } else if !event.project.trim().is_empty() {
            event.project.trim()
        } else {
            event.node_key.as_str()
        };

        let (title, fallback_body) = match event.state.as_str() {
            "waiting_input" => (
                format!("等待确认 · {display_name}"),
                "需要人工确认或审批".to_string(),
            ),
            "done" => (
                format!("任务完成 · {display_name}"),
                "本轮执行已完成".to_string(),
            ),
            _ => return None,
        };

        let detail = event.detail.trim();
        let body = if !detail.is_empty() {
            if !event.project.trim().is_empty() && event.title.trim() != event.project.trim() {
                format!("[{}] {}", event.project.trim(), detail)
            } else {
                detail.to_string()
            }
        } else if !event.project.trim().is_empty() && event.title.trim() != event.project.trim() {
            format!("[{}] {}", event.project.trim(), fallback_body)
        } else {
            fallback_body
        };

        Some(NotificationAction {
            node_key: event.node_key.clone(),
            title,
            body,
            state: event.state.clone(),
            flash_taskbar: config.flash_taskbar,
            show_toast: true,
        })
    }

    fn record_seen(&mut self, key: String) {
        if self.seen_set.insert(key.clone()) {
            self.seen_order.push_back(key);
            while self.seen_order.len() > MAX_DEDUP_ENTRIES {
                if let Some(evicted) = self.seen_order.pop_front() {
                    self.seen_set.remove(&evicted);
                }
            }
        }
    }
}
