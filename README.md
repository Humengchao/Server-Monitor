# Server Monitor

[English](README_EN.md)

基于 Web 的服务器监控平台，支持实时 SSH 终端。

---

## 在线站点

- 🌐 [公开探针 / 服务状态页](http://svr.hmchxd.com/status)

公开探针每 10 秒刷新一次，展示已开启“在公开状态页显示”的服务器真实名称、手动配置的公开位置、标签、可用性以及取整后的 CPU、内存和运行时间等健康指标，支持按服务器名称搜索。新服务器默认公开，可在新建或编辑表单中手动关闭“在公开状态页显示”；接口继续隐藏连接地址（IP / 主机名）、端口、SSH 用户、凭据、备注和数据库 ID。

> **安全提示：** 管理功能涉及登录令牌和 SSH 凭据，请仅在域名已配置有效 HTTPS 证书并强制跳转 HTTPS 后使用。上面的链接仅指向公开状态页。

---

## 技术栈

| 层级 | 技术 |
|---|---|
| 后端 | Go + Gin + PostgreSQL |
| 前端 | React 19 + TypeScript + Vite + Ant Design |
| 实时通信 | WebSocket（SSH 终端） |
| 状态管理 | Zustand |
| 图表 | Recharts |
| 容器化 | Docker + Docker Compose |
| CI/CD | GitHub Actions → GitHub Container Registry |

---

## 主要功能

| 模块 | 能力 | 截图 |
|---|---|---|
| 服务器面板 | 卡片 / 列表双视图（记忆选择）、搜索、按标签与在线 / 离线 / 待采集状态筛选；告警、高资源占用、30 天内到期快捷筛选；按 CPU / 内存 / 磁盘 / 运行时长 / 到期时间排序 | [服务器卡片](docs/screenshots/web/zh/dashboard.webp) · [列表与批量选择](docs/screenshots/web/zh/batch.webp) |
| 概览指标 | 总数与采集状态、平均 CPU 与内存、在线内存 / 磁盘容量与网络总速率、有效样本覆盖数量、按月折算并换算币种的支出汇总 | [概览指标](docs/screenshots/web/zh/overview.webp) |
| 机器详情 | 资源指标磁贴、CPU / 内存 / 网络 / 磁盘 I/O / 负载 / 延迟图表（自适应单位、随明暗主题切换）、时间范围预设与自定义区间、历史数据导出 CSV | [历史图表](docs/screenshots/web/zh/server-detail.webp) |
| 告警中心 | 阈值规则 + 告警时间线，支持 Telegram、企业微信、钉钉、SMTP 邮件和 Webhook 渠道、测试发送、投递记录与失败重试 | [告警时间线](docs/screenshots/web/zh/alerts.webp) · [阈值规则](docs/screenshots/web/zh/alert-rules.webp) · [通知渠道](docs/screenshots/web/zh/notification-channels.webp) · [投递记录](docs/screenshots/web/zh/notifications.webp) |
| 批量操作 | 多选服务器后批量打/去标签、批量删除、导出资产清单 CSV、在最多 50 台上并发执行同一条命令并逐台查看结果 | [列表与批量选择](docs/screenshots/web/zh/batch.webp) |
| 进程管理 | 详情页实时进程表，可按 PID / 用户 / CPU / 内存 / RSS / 运行时长排序，支持搜索、暂停自动刷新、结束进程（SIGTERM / SIGKILL） | [进程列表](docs/screenshots/web/zh/processes.webp) |
| 可用性统计 | 24 小时 / 7 天 / 30 天观测可用率，30 天每日条带与中断记录，概览页展示全站均值，公开状态页展示 30 天 SLA | [可用率与中断](docs/screenshots/web/zh/availability.webp) |
| 服务与端口 | 详情页 systemd 单元列表（失败优先）与启动/停止/重启/重载，以及监听端口表并按监听地址标注可达范围 | [服务](docs/screenshots/web/zh/services.webp) · [监听端口](docs/screenshots/web/zh/ports.webp) |
| 运维操作 | SSH 网页终端、Docker 容器管理（启停 / 日志 / 交互终端、CPU / 内存 / 磁盘占用）、SSH 凭据集中管理、备注 | [SSH 终端](docs/screenshots/web/zh/ssh-terminal.webp) · [Docker 容器](docs/screenshots/web/zh/docker.webp) · [SSH 凭据](docs/screenshots/web/zh/credentials.webp) |
| Agent 接入 | Linux / Windows 主动出站接入，保留终端、文件和主机管理能力；支持登记、升级、撤销与卸载 | [Agent 状态](docs/screenshots/web/zh/agent.webp) |
| 网络质量 | 自选面板或已管理主机为探测点，独立 ICMP 包计数、丢包/RTT 历史与多探测点对比 | [网络趋势](docs/screenshots/web/zh/network.webp) |
| 日志排障 | journald 时间/服务/级别/字面关键词查询、Docker 双流日志、游标短轮询；告警和服务一键带上下文跳转 | [主机日志](docs/screenshots/web/zh/logs.webp) |
| 配置备份 | 密码加密导出与预览恢复，可选包含凭据；跨实例重建关联，导入默认私有并暂停自动任务 | [备份与恢复预览](docs/screenshots/web/zh/backups.webp) |
| AI 助手 | 全账号监控分析、历史趋势与告警规则联动；多供应商及 CPA 接入、模型同步、Markdown、三级审批、Skills 与 MCP HTTP 插件 | [AI 分析](docs/screenshots/web/zh/ai.webp) · [模型服务](docs/screenshots/web/zh/ai-providers.webp) |
| 账号安全 | 修改密码，并即时登出其他设备上的会话 | [账号安全设置](docs/screenshots/web/zh/account-security.webp) · [登录历史](docs/screenshots/web/zh/login-history.webp) · [会话过期提示](docs/screenshots/web/zh/session-expired.webp) |
| 公开状态页 | 逐台选择公开，显示真实名称与健康指标；丢包只展示真实本地探测结果，无数据时显示「—」 | [公开状态页](docs/screenshots/web/zh/public-status.webp) |
| 文件管理 | 浏览主机或容器目录，编辑 UTF-8 文本，上传和下载文件 | [文件浏览](docs/screenshots/web/zh/file-browser.webp) · [文本编辑](docs/screenshots/web/zh/files.webp) |
| 自动续期 | 符合观测可用率与在线条件时自动顺延到期日，可按服务器关闭 | [自动续期设置](docs/screenshots/web/zh/expiry-renewal.webp) |

### Agent、网络、日志与备份

侧栏“AI 助手”支持配置自己的模型服务和密钥，使用现有 SSH / Agent 权限执行服务器任务，例如安装并检查 Nginx。
任务在后台运行，支持取消、历史记录及文件修改备份。默认标准模式对高风险命令确认，也可选只读或完全自动；可绑定 Markdown Skills 和 MCP HTTP 插件。使用方法和执行边界见 [AI 服务器助手](docs/ai.md)。

添加服务器时可选择 SSH 或“安装 Agent”。Agent 支持 Linux / Windows 的 amd64、arm64，默认以 Linux root / Windows LocalSystem 服务身份运行，操作权限与同身份的 SSH 接入一致；无需上传 SSH 密码或私钥。两种系统各自的工具和权限要求仍适用，Windows 系统日志目前不提供 journald 查询。安装需要有效 HTTPS 面板，详细步骤见 [Agent 接入与维护](docs/agent.md)。

网络检查由用户明确选择本账号的来源与目标，每分钟独立采样；真实发出/收到包数决定丢包率，探测失败与未知不等同于 100% 丢包。日志页提供有界查询与可取消跟随，告警跳转携带主机及事件前后十分钟窗口。范围与限制见 [网络监测与日志排障](docs/network-logs.md)。

“备份恢复”可导出加密配置包，并在另一实例预览后恢复。恢复不会覆盖已有服务器，导入主机默认私有，采集、自动续期、告警、渠道和网络检查保持暂停；Agent 需要重新登记。见 [配置备份与恢复](docs/backups.md)。

“通知中心”统一管理 Telegram、企业微信、钉钉、SMTP 邮件与通用 Webhook，支持测试发送、投递历史及规则选择多个渠道。配置与投递口径见 [通知渠道说明](docs/notifications.md)。

### 文件管理与 Docker 自动加载

Web 新增主机/容器文件浏览、UTF-8 文本编辑及上传下载；Docker 页打开后自动分批加载容器。入口、支持范围、文件大小限制、外层代理配置见 [文件管理说明](docs/web-files.md)。

### Web 总览数据口径

- **待采集**表示尚无有效采样时间；**离线**表示有历史采样、但已超过两分钟未更新。待采集不代表主机可达，离线告警仍由已有规则判定。
- CPU / 内存均值仅使用在线主机的有效数据；资源汇总按已用容量之和 ÷ 总容量之和计算，各项注明样本覆盖数。未知容量显示「—」。
- 离线主机保留历史资源占比并标明采样时间，实时网络 / 磁盘速率显示「—」；资源排序优先展示当前有效值。
- 资源快捷筛选使用 CPU、内存或磁盘 ≥ 90% 的在线采样；到期筛选含已过期主机。快捷筛选可与搜索、标签、采集状态组合，并可一键清除。

### 自动更新到期日期

后端每 10 分钟检查一次：主机已过期**超过 10 天**、当前在线，且最近完整 24 小时的观测可用率 **≥99%** 时，从原到期日顺延一个自然月。默认按北京时间计算月份，月底对齐到目标月份最后一天，例如 1 月 31 日延至 2 月 28/29 日。该功能更新面板记录中的到期日期。

历史不足 24 小时、当前采集失败或离线时不更新。每次调整与判定依据在数据库中一并记录，多实例和重启不会重复调整；若原日期过早、顺延一个月后仍过期超过十天，也不会连续补上多个月，需要手动校正基础日期。服务器编辑表单可逐台关闭自动顺延；设置 `AUTO_RENEW_EXPIRY=false` 可全局停用，`EXPIRY_TIMEZONE` 可指定日历时区（默认 `Asia/Shanghai`）。打开编辑表单后发生自动续期时，保存会提示日期冲突，防止旧表单覆盖新日期。

### 告警

告警规则在后端独立评估（默认每 30 秒一轮，`ALERT_INTERVAL`），只读取数据库中的最新采样，不会额外连接被监控主机。

- **指标**：CPU、内存、磁盘使用率（%），1 分钟负载、网络延迟（ms），以及主机离线。
- **持续时长**：阈值需连续满足设定时长才会开启告警，避免瞬时毛刺造成误报；离线规则最短 2 分钟，与面板的在线判定保持一致。
- **作用范围**：可指定单台服务器，或留空以覆盖全部服务器（含之后新增的）。
- **通知**：规则可选择多个 Telegram、企业微信、钉钉、SMTP 或 Webhook 渠道，也兼容原有直接 Webhook URL。触发与恢复通知随事件写入持久化队列，失败后退避重试；同一规则/主机保持顺序。可在通知中心测试渠道、查看投递结果；配置见 [通知渠道说明](docs/notifications.md)，载荷与稳定投递 ID 见 [docs/API.md](docs/API.md)。
- **状态持久化**：进行中的告警和待投递通知在重启后继续处理；网络响应丢失可能造成同一投递 ID 重发。主机长时间失联时阈值类告警自动收敛为已恢复，不会永久挂起。

### 可用性统计

可用率按**观测口径**计算：窗口内实际落库的指标样本数 ÷ 应落库的样本数。它衡量的是"我们是否看得到这台主机"，
而不是主机自身的 uptime 计数器——面板或其数据库不可用的时段，会同时计入所有服务器的不可用时间。界面上固定标注了这一口径。

- **三个窗口**：24 小时与 7 天读一分钟汇总层，30 天读 15 分钟层（一分钟层只保留 30 天，且逐台扫描它约是 20 倍的索引开销，而这点精度在一个月尺度上并不可见）。
- **不冤枉新机器**：窗口起点会夹到服务器的创建时刻，刚加入的主机不会因为"加入之前没有数据"而被判为不可用；此时界面标注实际统计区间比标签更短。窗口尚未跨过一个完整的桶时显示「—」而不是 0%。
- **不永远差一个桶**：窗口终点对齐到该汇总层的桶边界。正在填充中的桶还没有汇总落库，若把它算进应采集数，任何健康主机都永远到不了 100%。
- **每日条带**：30 天逐日着色，与旁边的 30 天百分比同层统计，两者的数字因此一致。全天中断的那一天在查询结果里根本没有行，会被显式补齐，不会从图上消失；条带高度固定、只用颜色表达高低，否则 0% 的那天会是一根看不见的零高度条。服务器尚不存在的日子画成斜纹留白，与「整天 0%」区分开。
- **中断记录**：由相邻汇总桶之间超过 2 分钟的间隔推导，最多列出最近 50 条，尚未恢复的一条会标为「进行中」。从未上报过任何样本的主机显示「暂无历史」，而不是「无中断」——没有样本可以作为中断的起点。

---

### 服务与端口

详情页新增「服务」与「端口」两个标签页，都走已有的 SSH 连接缓存，轮询只花一个 session。

**服务**

- **读取**：优先 `systemctl list-units`，再补一次 `list-unit-files` 拿开机启动状态；没有 systemd 的主机（多数容器、老式 sysvinit）回退到 `service --status-all`。
- **区分三种「问不到」**：没装 systemd、装了但当前 SSH 用户问不到、以及主机根本没有任何服务管理器 —— 三者提示完全不同。特别地，在 systemd 主机上**不会**回退去读 init 脚本：无特权读取会把正在服务的 nginx 报成已停止，给出确定错误的数据比承认问不到更糟。
- **排序**：失败 → 运行中 → 启动中 → 其余，各组内按名称排序。列表上限 500 条，因此被截断掉的一定是最不需要关注的那些。
- **状态显示**：`active` 旁边带上 `sub` 状态（running / exited / dead）—— 它才是区分「一次性任务已完成」和「守护进程已死」的字段。开机启动状态为空显示为 `—`，不会当作「已禁用」。
- **控制**：启动 / 停止 / 重启 / 重载。四个动词用文字而非图标 —— 重启和重载在小尺寸下都是「一圈箭头」，而选错不是无伤大雅的失误：重启会断开该服务上的所有连接。`reload` 单列一个动词正是因为它不断连接；Windows 没有对应语义，会直接拒绝而不是悄悄降级为重启。
- **不提权**：以服务器配置的 SSH 用户执行，不尝试 sudo。无权时把主机自身的拒绝信息原样展示。单元名经严格白名单校验（且在建立连接之前），shell 元字符一律拒绝。

**端口**

- **读取**：`ss -tulnp`，失败回退 `netstat -tulnp`。两者格式差别不小，各有独立解析：UDP 在 ss 里的状态是 `UNCONN` 而非 `LISTEN`，按字面过滤会丢掉全部 UDP 监听；netstat 的进程列装的是被列宽截断的进程标题（sshd 显示为 `sshd: /usr/sbin`）。
- **可达范围**：由监听地址推导并着色 —— 通配监听（`0.0.0.0` / `::`）标为公网可达并单独提示，RFC1918 与 link-local 标为内网，`127.0.0.0/8` 与 `::1` 标为仅本机。这是这个页面的主要价值：它直接回答「谁能连上这个端口」。
- 常见端口会显示服务名（22 → ssh，5432 → postgres）。进程归属为空表示当前 SSH 用户无权查看，不代表没有归属进程。

---

### 批量操作

在服务器面板点击「批量选择」进入多选，卡片与列表视图均可勾选，底部浮出操作栏。

- **批量标签 / 批量删除 / 导出清单**：标签添加是幂等的；删除会级联清理历史指标、告警记录与标签关联；导出的清单不含任何密钥（接口本身就不返回）。
- **批量执行命令**：最多 50 台，8 台并发，单台限时 60 秒、输出上限 64 KB。执行前的确认弹窗会完整列出命令和全部目标主机；命令必须为单行，含 `rm -rf`、`reboot`、写块设备等模式时会额外提示。
- 逐台返回退出状态与合并输出（stdout + stderr），**单台失败不影响其余主机**。以服务器配置的 SSH 用户执行，不会尝试 sudo 提权。

---

## 安全设计

### 密码安全

- 用户密码使用 **bcrypt**（cost factor 12）哈希存储，即使数据库泄露也无法还原明文密码
- 密码要求最少 6 位，用户名 3-64 位，防止弱口令

### SSH 凭据加密

- 所有服务器的 SSH 密码和密钥在写入数据库前使用 **AES-256-GCM** 加密
- 加密密钥独立于数据库存储（通过环境变量 `ENCRYPTION_KEY` 注入），数据库泄露也无法解密凭据
- AES-256-GCM 提供认证加密（Authenticated Encryption），同时保证机密性和完整性

### 认证与授权

- 基于 **JWT（HS256）** 的无状态认证，Token 有效期 72 小时
- **修改密码会立即吊销旧会话并关闭旧 SSH/Docker 终端**：Token 必须包含 `exp`、`iat` 和与数据库一致的精确 `session_version`，同一秒内改密也能撤销旧 Token。发起修改的页面收到新 Token。
- SSH 默认要求固定通过可信渠道核验的主机公钥，Windows 密码登录同样校验；部署迁移步骤见 [发布文档](docs/web-deployment.md)。
- 所有 API 请求通过 Bearer Token 认证，WebSocket 通过子协议传递 Token，避免令牌进入 URL 和访问日志
- 所有受保护的管理 API 查询强制按 `user_id` 过滤，**用户之间数据完全隔离**；公开探针使用独立的最小化数据模型，公开真实服务器名称与健康指标，不返回连接信息、凭据、备注和数据库 ID

### 接口防护

- 登录和注册接口启用 **令牌桶限流**（5 次/分钟/IP），防止暴力破解和恶意注册
- 注册接口默认开放；账号创建完毕后可用 `ALLOW_REGISTRATION=false` 关闭，此后 `POST /api/auth/register` 一律返回 403
- 请求参数通过结构体绑定自动校验，防止非法输入
- 支持配置 CORS 白名单，限制跨域请求来源
- 告警 Webhook **默认拒绝内网目标**：解析到 loopback / RFC1918 / link-local / CGNAT 地址的地址会在保存时被拒绝，且请求不跟随重定向，避免被当作 SSRF 跳板探测服务端内网（可用 `ALLOW_PRIVATE_WEBHOOKS=true` 显式放开）。Webhook 自测接口另有 6 次/分钟/IP 限流

### 传输安全

- 支持 TLS/HTTPS（可配置证书和私钥文件）
- 生产环境建议通过反向代理（Nginx）启用 HTTPS

### 部署安全

- Docker 镜像基于 **Alpine Linux 最小化构建**，减少攻击面
- 后端容器内进程以 **非 root 用户** 运行，仅 `ping` 二进制携带 `CAP_NET_RAW` 能力用于延迟探测
- 应用敏感配置保存在服务器权限为 0600 的 `shared/.env`；GitHub Secrets 仅保存部署身份、主机指纹和镜像访问凭据，不写入代码
- 数据库使用 `ON DELETE CASCADE` 外键约束，确保数据一致性

---

## 仓库结构

| 目录 | 内容 |
|---|---|
| `web/` | 网页版：`backend/`（Go + Gin）、`frontend/`（React）与 `docker-compose.yml`，由 GitHub Actions 构建镜像并部署 |
| `macos/` | macOS 原生客户端（SwiftUI，纯本地，不依赖服务端） |
| `windows/` | Windows 原生客户端（.NET 10 + WPF，纯本地，不依赖服务端） |
| `docs/` | 接口文档 [`API.md`](docs/API.md) 与截图 |

三个客户端各有自己的工作流：改 `web/` 触发网页版部署，改 `macos/`、`windows/` 只触发各自的构建，互不影响。

## 原生客户端

`macos/` 下是一个纯本地的 SwiftUI 菜单栏应用，不依赖本项目的服务端：它直接用系统 `ssh` 连接各台主机采集指标（Linux 与 Windows），历史存在本机 SQLite，界面对标 SwiftServer——仪表板、机器详情卡片、Docker、SFTP、终端、代码片段、vnStat 流量统计，并常驻菜单栏在后台持续轮询与告警。构建、测试与打包见 [`macos/README.md`](macos/README.md)。

`windows/` 是功能对等的 Windows 版（.NET 10 + WPF），同样纯本地、同样直连主机，托盘常驻：仪表板、机器详情、Docker 五表、SFTP、终端、代码片段、SSH 密钥、会话历史、Toast 告警与开机自启，界面文案与 macOS 端同源。默认走进程内的 SSH 长连接（相当于 macOS 端的 ControlMaster；Windows 自带的 ssh.exe 不支持连接复用），需要 Match 块、证书或真正的 ssh-agent 的主机可以逐台改用系统 ssh.exe。构建、测试、打包与已知缺口见 [`windows/README.md`](windows/README.md)，技术决策与分阶段计划见 [`windows/PLAN.md`](windows/PLAN.md)。

发布包是自包含单文件，目标机器不需要装 .NET；但**没有代码签名**，首次运行 SmartScreen 会拦一次。

## 快速开始

```bash
# 后端
cd web/backend
cp .env.example .env   # 编辑配置文件
go run ./cmd/server

# 前端
cd web/frontend
npm install && npm run dev
```

---

## 部署

项目通过 GitHub Actions 自动构建 Docker 镜像并部署到服务器。Push 到 `main` 分支或手动触发 workflow 即可。

发布前执行后端测试与前端浏览器回归，按本次 SHA 发布；部署后校验数据库就绪与生产页面，失败自动回滚。生产配置持久保存在 `/opt/server-monitor/shared/.env`，首次升级自动保留旧 `web/.env`，不再从 GitHub Secrets 重写应用配置。**新部署须先配置 shared/.env**；迁移、必要配置、手动回滚与保留策略见 [Web 发布说明](docs/web-deployment.md)。

### 前置条件

- 服务器已安装 Docker 和 Docker Compose
- 服务器已配置 PostgreSQL 数据库
- 域名已解析到服务器 IP

### 配置 GitHub Secrets

在仓库的 **Settings → Secrets and variables → actions** 中添加以下 Secrets：

| Secret | 说明 | 示例 |
|---|---|---|
| `DEPLOY_HOST` | 服务器 IP 或域名 | `1.2.3.4` |
| `DEPLOY_USER` | SSH 登录用户名 | `root` |
| `DEPLOY_KEY` | 专用部署 SSH 私钥 | - |
| `DEPLOY_HOST_FINGERPRINT` | 独立可信渠道核验的 SSH 主机指纹 | `SHA256:...` |
| `DOMAIN` | 网站域名 | `svr.hmchxd.com` |
| `GHCR_PAT` | GitHub 个人访问令牌（read:packages 权限） | 见下方说明 |

> `GITHUB_TOKEN` 由 GitHub 自动提供，无需手动配置。
>
> **GHCR_PAT 说明**：部署服务器需要从 GitHub Container Registry 拉取私有镜像，请到 [GitHub Settings → Tokens](https://github.com/settings/tokens) 创建一个 Personal Access Token (classic)，勾选 `read:packages` 权限，将生成的 token 填入此 Secret。

---

## 效果图

截图来自实际运行的 Web 界面，使用演示服务器与示例数据。点击图片可查看原尺寸。

<details open>
<summary>服务器总览</summary>

| 服务器卡片 | 概览指标 |
| :---: | :---: |
| [![服务器卡片与状态筛选](docs/screenshots/web/zh/dashboard.webp)](docs/screenshots/web/zh/dashboard.webp) | [![全站在线资源、样本覆盖与月度支出](docs/screenshots/web/zh/overview.webp)](docs/screenshots/web/zh/overview.webp) |

| 历史图表 | 可用率与中断 |
| :---: | :---: |
| [![单台机器的资源指标与历史图表](docs/screenshots/web/zh/server-detail.webp)](docs/screenshots/web/zh/server-detail.webp) | [![24 小时、7 天、30 天可用率和中断记录](docs/screenshots/web/zh/availability.webp)](docs/screenshots/web/zh/availability.webp) |

| 列表与批量选择 | 自动续期设置 |
| :---: | :---: |
| [![勾选多台服务器后的批量操作栏](docs/screenshots/web/zh/batch.webp)](docs/screenshots/web/zh/batch.webp) | [![服务器编辑表单中的自动顺延与公开设置](docs/screenshots/web/zh/expiry-renewal.webp)](docs/screenshots/web/zh/expiry-renewal.webp) |

</details>

<details>
<summary>告警与通知</summary>

| 告警时间线 | 阈值规则 |
| :---: | :---: |
| [![进行中的告警与阈值事件](docs/screenshots/web/zh/alerts.webp)](docs/screenshots/web/zh/alerts.webp) | [![按指标、阈值、持续时长配置的告警规则](docs/screenshots/web/zh/alert-rules.webp)](docs/screenshots/web/zh/alert-rules.webp) |

| 通知渠道 | 投递记录 |
| :---: | :---: |
| [![Telegram、邮件与 Webhook 渠道配置](docs/screenshots/web/zh/notification-channels.webp)](docs/screenshots/web/zh/notification-channels.webp) | [![通知投递状态、尝试次数与失败重试](docs/screenshots/web/zh/notifications.webp)](docs/screenshots/web/zh/notifications.webp) |

</details>

<details>
<summary>主机与容器运维</summary>

| 进程列表 | 服务 |
| :---: | :---: |
| [![支持排序、搜索与控制的实时进程列表](docs/screenshots/web/zh/processes.webp)](docs/screenshots/web/zh/processes.webp) | [![systemd 单元状态与启动、停止、重启、重载操作](docs/screenshots/web/zh/services.webp)](docs/screenshots/web/zh/services.webp) |

| 监听端口 | Agent 状态 |
| :---: | :---: |
| [![监听地址、进程与可达范围](docs/screenshots/web/zh/ports.webp)](docs/screenshots/web/zh/ports.webp) | [![已连接的 Windows Agent 及其版本、运行身份和管理按钮](docs/screenshots/web/zh/agent.webp)](docs/screenshots/web/zh/agent.webp) |

| Docker 容器 | SSH 终端 |
| :---: | :---: |
| [![容器状态、资源占用和运维操作](docs/screenshots/web/zh/docker.webp)](docs/screenshots/web/zh/docker.webp) | [![在浏览器中查看命令输出的 SSH 终端](docs/screenshots/web/zh/ssh-terminal.webp)](docs/screenshots/web/zh/ssh-terminal.webp) |

| SSH 凭据 |
| :---: |
| [![可在多台服务器间复用的 SSH 凭据](docs/screenshots/web/zh/credentials.webp)](docs/screenshots/web/zh/credentials.webp) |

</details>

<details>
<summary>网络与日志</summary>

| 网络趋势 | 主机日志 |
| :---: | :---: |
| [![对比不同探测点的延迟和丢包](docs/screenshots/web/zh/network.webp)](docs/screenshots/web/zh/network.webp) | [![按服务和时间范围查询 journald 日志](docs/screenshots/web/zh/logs.webp)](docs/screenshots/web/zh/logs.webp) |

</details>

<details>
<summary>文件与备份</summary>

| 文件浏览 | 文本编辑 |
| :---: | :---: |
| [![主机文件列表、路径和上传下载入口](docs/screenshots/web/zh/file-browser.webp)](docs/screenshots/web/zh/file-browser.webp) | [![文件管理中的 YAML 编辑器](docs/screenshots/web/zh/files.webp)](docs/screenshots/web/zh/files.webp) |

| 备份与恢复预览 |
| :---: |
| [![加密配置备份和恢复前的清单预览](docs/screenshots/web/zh/backups.webp)](docs/screenshots/web/zh/backups.webp) |

</details>

<details>
<summary>AI 助手与账号</summary>

| AI 分析 | 模型服务 |
| :---: | :---: |
| [![AI 助手的全局巡检结果、历史对话与追问框](docs/screenshots/web/zh/ai.webp)](docs/screenshots/web/zh/ai.webp) | [![AI 模型服务的配置界面](docs/screenshots/web/zh/ai-providers.webp)](docs/screenshots/web/zh/ai-providers.webp) |

| 账号安全设置 | 登录历史 |
| :---: | :---: |
| [![修改密码及撤销其他设备会话的账号安全设置](docs/screenshots/web/zh/account-security.webp)](docs/screenshots/web/zh/account-security.webp) | [![成功与失败的登录记录](docs/screenshots/web/zh/login-history.webp)](docs/screenshots/web/zh/login-history.webp) |

| 会话过期提示 |
| :---: |
| [![登录页上的会话过期提示](docs/screenshots/web/zh/session-expired.webp)](docs/screenshots/web/zh/session-expired.webp) |

</details>

<details>
<summary>公开状态页</summary>

| 公开状态页 |
| :---: |
| [![公开探针的全站概览、主机健康与可用率](docs/screenshots/web/zh/public-status.webp)](docs/screenshots/web/zh/public-status.webp) |

</details>

---

## TODO

- [x] **CI/CD 集成** — GitHub Actions 自动 lint / build / test / deploy
- [x] **修改机器信息** — 已添加的服务器支持修改 host / port / SSH 凭据等配置
- [x] **登录历史** — 登录成功后右下角弹窗显示上次登录的 IP、时间和地理位置
- [x] **Docker 管理** — 机器详情页可查看 Docker 容器列表、状态及 CPU / 内存 / 磁盘占用
- [x] **SSH 密钥管理** — 独立管理 SSH 密钥（创建、命名、关联服务器），避免重复粘贴
- [x] **SSH 账号密码管理** — 像管理 SSH 密钥一样管理通用的账号密码
- [x] **账号密码管理** — 设置页可修改密码，并即时吊销其他设备上的会话
- [x] **机器组 / 批量操作** — 标签已承担分组职责，本项落地为批量操作：批量标签、批量删除、批量执行命令、导出清单
- [x] **可用性统计** — 观测口径的 24h / 7d / 30d 可用率、每日条带与中断记录，详见下文
- [x] **服务管理 / 端口检查** — systemd 单元列表与控制、监听端口及其可达范围，详见下文
- [x] **进程列表** — 详情页实时进程表，支持排序、搜索与结束进程
- [x] **磁盘占用** — 详情页展示当前磁盘使用占比
- [x] **告警通知** — 阈值规则（CPU / 内存 / 磁盘 / 负载 / 延迟 / 离线）+ Webhook 推送，详见下文
- [x] **公开探针** — 公开状态页和最小化状态 API 展示真实服务器名称与健康指标，隐藏连接信息、凭据、备注和数据库 ID
