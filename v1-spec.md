# 活跃会话树形终端驾驶舱（v1 需求与架构设计）

> [!NOTE]
> 本文档沉淀了前期调研与 Step 0（`xterm.js` + `tmux` + `agy`）手感验证后的最终需求与架构决策，供进入实现前确认。

## 1. 产品定位与核心原则

| 维度 | AgentsView（已有） | 本工具：活跃会话驾驶舱（新建） |
|---|---|---|
| **定位** | 历史档案馆（全量检索、复盘、统计、完整谱系） | **活跃驾驶舱（注意力保护、实时终端操控、任务树推进）** |
| **可见范围** | 全量历史会话 | 仅展示**当前活跃 `tmux` 会话** + **支撑树结构所必需的完整灰显祖先链** |
| **架构关系** | 单一事实来源（Source of Truth） | **独立伴生服务**（独立仓库，零侵入 `agentsview` fork，不影响合并 upstream） |
| **底层保活** | — | 直接复用远端 `whr-pc-ubuntu` 上的 **`tmux`**（关窗/休眠保活、零迁移成本、随时可 SSH `tmux attach` 兜底） |
| **客户端形态** | 浏览器 / Tauri | **Windows Tauri 薄客户端**为主（独占快捷键、系统托盘、原生提醒），**浏览器访问兜底** |

---

## 2. 系统总体架构

```mermaid
flowchart LR
    subgraph Win["Windows 本机"]
        Tauri["Tauri v2 薄客户端 (WebView2)<br/>快捷键透传 / 系统托盘 / 原生 Toast / 任务栏闪烁"]
        Browser["浏览器兜底 (Edge/Chrome)"]
    end

    subgraph Ubuntu["whr-pc-ubuntu (Tailscale)"]
        Caddy["现有 Caddy HTTPS<br/>仅 https://av.whrpc/term/"]
        App["伴生 Go 服务 (systemd --user)<br/>WebUI + PTY/WS + 状态聚合 + 树投影"]
        LocalDB[("伴生 SQLite<br/>hidden_sessions / pending_continuations / prefs")]
        Tmux["tmux Server<br/>agy / agy2~4 / claude / shell"]
        Adapters["Agent Provider 适配器<br/>v1: AGY Hooks + /proc fd 探测<br/>后续可扩展 Claude / Codex 等"]
        AV["AgentsView API<br/>127.0.0.1:22000"]
    end

    Tauri -->|Tailscale HTTPS + WSS| Caddy
    Browser -->|Tailscale HTTPS + WSS| Caddy
    Caddy -->|handle_path /term/*| App
    App -->|creack/pty attach| Tmux
    App --> LocalDB
    Adapters -->|HTTP 事件 + fd 扫描| App
    App <-->|REST API 读写树与 continuations| AV
```

### 关键架构决策
1. **统一 C/S 前端**：前端（Svelte/TS + `@xterm/xterm` WebGL）内嵌在远端 Go 服务中；Windows Tauri 薄客户端直接加载 `https://av.whrpc/term/`，日常迭代 UI/树逻辑**无需重新编译 Windows `.exe`**。
2. **多 Agent 通用底座（v1 先落地 AGY Provider）**：服务端按 `AgentProvider` 接口抽象进程识别、会话 ID 解析、Hook 事件接入、启动/复活命令生成与配色徽标；v1 优先完整实现 AGY（含多 profile `agy1~4`），后续接入 Claude / Codex / 其他 CLI 只需新增 Provider 即可复用整套树与终端能力。
3. **复用现有接入层**：仅在 `~/.agentsview/caddy/Caddyfile` 的 `https://av.whrpc` 块中通过 `handle_path /term/*` 反代到本服务（如 `127.0.0.1:22180`），不暴露到 `whrpc.searobin-alpha.ts.net`，自动复用现有 Tailscale 网段白名单与 OpenWrt LAN CA 证书。
4. **鉴权复用**：伴生服务在同用户下运行，调用本地 AgentsView API 时读取本机配置鉴权；伴生服务自身对外支持独立 Token 校验（首次在 Tauri / 浏览器保存）。

---

