# 更新日志 · Changelog

本文件按版本倒序记录每次发布的内容。中文版在前，英文版紧随其后；本次发布没有内容的分区整块省略。

版本号遵循 [SemVer](https://semver.org/lang/zh-CN/)，并与 `package.json` 的 `version` 一致；日期使用 `YYYY-MM-DD`。

## Unreleased Change

## [0.1.16] - 2026-12-23

#### 体验优化

- 事件管理列表新增「事件序号」列与「隐藏子事件」开关，可分页只查看根事件。
- 事件合并下拉选项显示事件序号、标题与发生时间，便于区分同名事件。
- 事件服务状态时间线对同一服务的多段区间先求并集（重叠或首尾相接的区间合并为一段并取最高影响等级），不再出现相邻分段。

#### 问题修复

- 修复直接创建为「已解决」的事件时 `resolved_at` 未写入的问题。

#### 其他变更

- 更新 API 文档并补充相关后端测试。

### English

#### Improved

- Added an "Event No." column and a "Hide sub-incidents" toggle to the incident management list, so only root incidents can be shown per page.
- Merge dropdown options now show the incident number, title, and occurrence time to help distinguish incidents with the same title.
- Service status timelines now merge multiple spans for the same service (overlapping or adjacent spans are combined into one with the highest impact level), so adjacent segments no longer appear.

#### Fixed

- Fixed the missing `resolved_at` value when creating an incident directly in the resolved state.

#### Other changes

- Updated the API documentation and added related backend tests.

## [0.1.15] - 2026-12-22

#### 新增功能

- 新增不稳定异常检测：短时间失败率过高时自动创建「服务不稳定」事件，可在「监控设置」中调整检测窗口、最少样本数、最少失败次数、失败率阈值与恢复稳定窗口；进程重启后可由近期心跳恢复检测窗口。
- 新增默认影响等级设置 `default_incident_impact`，自动创建和手动新建事件未指定时统一使用，默认 `major`。
- 事件详情页新增受影响服务状态时间线（公开端与管理端共用），合并事件会合并同一服务区间，维护时段优先展示。
- 公开状态页新增事件列表页 `/incidents`；首页事件区域改为展示最近 5 条并提供查看全部入口，事件卡片样式统一。
- 管理后台新增「监控设置」菜单。

#### 体验优化

- 调整事件合并规则：已解决事件也可作为主事件或被合并事件，同时阻止未解决事件挂到已解决主事件下。

#### 问题修复

- 修复系统设置页提交时会覆盖「监控设置」相关字段的问题，系统设置页现在只提交自身字段。

#### 其他变更

- 补充中英文文案、API 文档与后端测试。
- 拆分 README 中英文文件，并将英文设为默认 README。
- 升级前后端依赖，修复安全漏洞。

### English

#### Added

- Added instability detection: when the failure rate is too high within a short window, an "unstable service" incident is created automatically; the detection window, minimum samples, minimum failures, failure-rate threshold, and recovery stability window can be tuned under Monitor settings, and the window can be restored from recent heartbeats after a process restart.
- Added the `default_incident_impact` setting, used when automatic or manually created incidents do not specify an impact level; defaults to `major`.
- Added an affected-service status timeline to incident details (shared by the public and admin views); merged incidents combine spans for the same service, and maintenance windows take precedence.
- Added the public incident list page `/incidents`; the homepage incident section now shows the latest 5 incidents with a link to view all, with unified incident card styling.
- Added a Monitor settings menu to the admin panel.

#### Improved

- Adjusted incident merge rules: resolved incidents can now be the main or merged incident, while unresolved incidents are prevented from being attached under a resolved main incident.

#### Fixed

- Fixed the system settings page overwriting monitor-settings fields on save; it now submits only its own fields.

#### Other changes

- Added Chinese/English copy, API documentation, and backend tests.
- Split the README into Chinese and English files and made English the default README.
- Upgraded frontend and backend dependencies to fix security vulnerabilities.

## [0.1.14] - 2026-12-04

#### 新增功能

- 新增后台「邮件管理」页面：可按分类筛选、分页查看历史邮件投递记录，查看成功 / 失败状态、失败原因与纯文本正文。
- 邮件记录覆盖故障告警、恢复、升级、维护、证书、订阅、周报、月报与测试邮件，批量发送按收件人各记一条；记录默认保留 90 天，可通过 `EMAIL_LOG_RETENTION_DAYS` 配置，并提供 `/admin/email-logs` 与 `/admin/email-logs/:id` 接口。

#### 体验优化

- 公开状态页视觉与时间展示优化：顶部导航改为吸顶毛玻璃胶囊，主题按钮改为直接循环切换（浅色 / 深色 / 跟随系统），首页与事件详情页容器宽度统一为 864px。
- 服务列表、历史事件与时间线合并为单卡片内嵌分割线；维护计划改为蓝色提示卡片，新增开始倒计时与带星期的维护窗口时间。
- 时间展示统一带星期与 `Asia/Shanghai` 后缀；服务详情页标题移出卡片，指标与图表改用分割线分隔，热力图标题可隐藏。
- 状态矩阵格子收窄并微调圆角，悬浮提示去掉颜色圆点。

#### 其他变更

- 升级 Vite 至 `^6.4.6`。
- 更新 API 与数据库文档，同步 README 说明。

### English

#### Added

- Added an Email management page in the admin panel for browsing historical email deliveries with category filtering and pagination, including delivery status, failure reasons, and plain-text bodies.
- Email records cover alert, recovery, escalation, maintenance, certificate, subscription, weekly, monthly, and test emails; batch sends create one record per recipient. Records are retained for 90 days by default, configurable via `EMAIL_LOG_RETENTION_DAYS`, and are exposed through `/admin/email-logs` and `/admin/email-logs/:id`.

#### Improved

- Refined the public status page visuals and time display: a sticky glass-style top navigation, a theme button that cycles directly (light / dark / system), and a unified 864px container for the homepage and incident detail page.
- Combined the service list, past incidents, and timeline into a single card with inset dividers; maintenance plans now use a blue notice card with a start countdown and weekday-aware maintenance windows.
- Standardized time display with weekday and `Asia/Shanghai` suffix; moved the service detail title out of the card, separated metrics and charts with dividers, and made the heatmap title optional.
- Narrowed the status matrix cells with refined corner radius, and removed the color dot from tooltips.

#### Other changes

- Upgraded Vite to `^6.4.6`.
- Updated the API and database documentation and synced the README.

## [0.1.13] - 2026-10-28

#### 新增功能

- 新增 `TRUSTED_PROXIES` 可信代理配置：只有来自可信代理的请求才采信 `X-Forwarded-For` 等转发头，防止伪造来源 IP 绕过登录失败封禁。
- 事件自动合并新增 30 分钟合并时间窗，`auto_merge_threshold` 阈值真正生效。

#### 体验优化

- 管理端事件列表包含子事件并显示「子事件 #N」角标，事件详情与管理页同步展示合并 / 子事件关系。
- 探测任务列表去掉逐行补查 `server_id` 的 N+1 查询。

#### 问题修复

- 修复事件自动合并可能形成循环父子、导致子事件消失和 `affected_services` 丢服务的问题：自动合并串行化并禁止互为父子。
- 修复事件合并 / 拆分的并发与事务缺陷：改为仓储层事务方法，并发反向合并第二个请求返回 409，禁止合并进已解决事件，被合并事件的子树统一上提一层，拆分时清理父事件中仅由该子事件声明的服务。
- 修复事件解决不幂等与恢复通知重复发送的问题：解决时重读状态并清理内存指针，子事件随父事件解决并补写 `resolved_at`，人工解决 / 删除事件时恢复全部受影响服务（`affected_services` 与子事件）。
- 修复检查器重启后把仍在探测的服务误判为已恢复的问题，避免合并事件提前解决并发出假的恢复通知；人工解决后再次故障可立即重建事件。
- 修复通知白名单与订阅投递判断：合并事件的恢复 / 升级邮件与订阅推送按受影响服务集合判断，任一服务命中即投递，不再因主服务未勾选而整封丢失，`notify_services` 与 `email_enabled` 设置真正生效。
- 修复升级写回会复活已解决事件的问题（改为定向更新），并在启动清理时修复历史脏数据中的循环父子关系。
- 修复期望状态码 SQL 判定中「200,301-303,5xx」第二段之后的区间 / 通配全部失效的问题。
- 修复数据导入会级联删除探测任务、导致「导入成功但监控静默停止」的问题：导入后按默认阈值重建探测任务。
- 修复月度事件数按 UTC 而非北京时间切分、月边界相差 8 小时的问题。
- 修复订阅邮箱大小写混写产生重复订阅的问题，订阅邮箱统一归一化后查询 / 写入。
- 修复维护计划保存时未校验起止时间格式与先后顺序的问题。
- 修复登录限流与密钥限流的内存表可被伪造 IP 撑爆的问题，为内存表加上限。

#### 其他变更

- 新增事件生命周期、合并 / 拆分、成环修复、状态同步与期望状态码判定的回归测试。
- 更新 API 文档。

### English

#### Added

- Added the `TRUSTED_PROXIES` configuration: only requests from trusted proxies are trusted for `X-Forwarded-For` and other forwarding headers, preventing forged source IPs from bypassing the login failure ban.
- Incident auto-merging now has a 30-minute merge window, and the `auto_merge_threshold` setting now takes effect.

#### Improved

- The admin incident list now includes sub-incidents with a "Sub-incident #N" badge, and incident details and the admin page show merge/sub-incident relationships consistently.
- Removed the per-row `server_id` N+1 lookup from the probe task list.

#### Fixed

- Fixed incident auto-merging forming circular parent-child relationships, which could make sub-incidents disappear and drop services from `affected_services`; auto-merging is now serialized and incidents cannot become each other's parent.
- Fixed concurrency and transaction issues in incident merge/split: these are now repository-level transactional methods, the second of two concurrent reverse merges returns 409, merging into a resolved incident is forbidden, subtrees of merged incidents are lifted one level, and splitting removes services declared only by that sub-incident from the parent's `affected_services`.
- Fixed non-idempotent incident resolution and duplicate recovery notifications: resolution re-reads state and clears in-memory pointers, sub-incidents resolve together with their parent and get `resolved_at`, and manually resolving/deleting an incident restores all affected services (`affected_services` and sub-incidents).
- Fixed services still being probed being treated as recovered after a checker restart, which could resolve merged incidents early and send false recovery notifications; a new failure after manual resolution now rebuilds the incident immediately.
- Fixed notification allowlist and subscription delivery checks: recovery/escalation emails and subscriber pushes for merged incidents are evaluated against the set of affected services, so a matching service is enough instead of the whole message being dropped when the primary service is unchecked; `notify_services` and `email_enabled` now take effect properly.
- Fixed escalation write-backs reviving resolved incidents (now targeted updates), and startup cleanup now repairs circular parent-child relationships in legacy data.
- Fixed the expected-status-code SQL predicate where ranges/wildcards after the second item of "200,301-303,5xx" all failed.
- Fixed data import cascading into probe task deletion, which made monitoring silently stop after a successful import; probe tasks are now recreated with default thresholds after import.
- Fixed monthly incident counts being split by UTC instead of Beijing time, which shifted month boundaries by 8 hours.
- Fixed duplicate subscriptions caused by mixed-case emails; subscriber emails are now normalized before lookup and write.
- Fixed maintenance plan saves not validating the time format and ordering of start/end times.
- Fixed login and API key rate-limit in-memory tables being exhaustible with forged IPs by adding an upper bound.

#### Other changes

- Added regression tests for incident lifecycle, merge/split, cycle repair, status synchronization, and expected-status-code matching.
- Updated the API documentation.

## [0.1.12] - 2026-10-08

#### 体验优化

- 证书到期提醒邮件改为按 5 分钟聚合窗口合并投递：窗口内多个服务同时触发只发一封汇总邮件（主题为「N 个服务的证书即将到期」），只有一条时仍沿用原单服务邮件。
- 同一服务在窗口内只保留最新一条提醒并沿用最早的入队时间，避免被反复刷新导致窗口永不到期；聚合缓冲只保存在内存中，进程停止或退出时立即强制投递，避免已落库的提醒丢失。
- webhook 不参与邮件合并，仍按服务逐条推送。

#### 其他变更

- 新增多服务证书提醒的汇总主题文案（中 / 英），同步后台通知模板说明。
- Docker 镜像发布改为同时推送 Docker Hub（`motues/lumipulse`）与 GHCR，`docker-compose` 与 README 主推 Docker Hub 地址。
- 同步 `backend/README` 与 API 文档。

### English

#### Improved

- Certificate expiry reminder emails are now batched within a 5-minute window: when multiple services trigger in the same window, one combined email is sent (subject "N services have certificates expiring"); a single reminder still uses the original single-service email.
- Within the window, each service keeps only its latest reminder with the earliest enqueue time so repeated refreshes cannot postpone the window forever; the buffer lives only in memory and is flushed immediately on shutdown so already-persisted reminders are not lost.
- Webhooks are not batched and are still delivered per service.

#### Other changes

- Added combined certificate-reminder subject copy (Chinese/English) and synced the notification template description in the admin panel.
- Docker images are now published to both Docker Hub (`motues/lumipulse`) and GHCR, with `docker-compose` and the README recommending Docker Hub.
- Synced `backend/README` and the API documentation.

## [0.1.11] - 2026-09-25

#### 新增功能

- 新增按服务的首页展示内容配置：管理后台可为每个服务选择公开状态页展示哪些内容块（在线率 / 响应时间、探测频率、证书到期、24 小时延迟曲线、热力图、服务历史矩阵），管理后台始终展示全部。
- 新增维护期失败统计：`ServiceDaily` 增加 `maintenance_count`，维护窗口内的失败不计入可用率，但在 90 天矩阵中以蓝色单独展示。

#### 体验优化

- 优化首页服务聚合（分组）的展开 / 收起：加入平滑的高度过渡动画，折叠箭头与融合状态标签同步过渡。
- 分组展开后的服务名后新增网址图标，悬浮显示完整 URL，点击在新窗口打开；提示框改用 `fixed` 定位，避免被折叠动画的 `overflow` 裁掉。
- 优化移动端热力图：窄屏（<768px）把一天聚合成 8 个 3 小时格子（按成功样本数加权）。
- 维护期故障独立配色：维护窗口内的失败探测（延迟曲线 / 热力图）与维护中的服务状态统一用蓝色展示，与真实故障的红色区分。

#### 问题修复

- 修复响应时间热力图色阶：改为「相对色阶 + 绝对下限」，平均延迟整体低于 200ms 的服务不再被染成橙色。

#### 其他变更

- 更新 API 与数据表文档，同步 README 功能说明。

### English

#### Added

- Added per-service homepage content configuration, letting admins choose which content blocks appear on the public status page for each service (uptime / response time, probe interval, certificate expiry, 24-hour latency chart, heatmap, service history matrix); the admin panel always shows all blocks.
- Added maintenance-period failure tracking: `ServiceDaily` now records `maintenance_count`; failures inside maintenance windows are excluded from uptime but shown separately in blue in the 90-day matrix.

#### Improved

- Smoothed the expand / collapse animation for grouped services on the homepage, including the chevron and combined status badge.
- Added a URL icon after each service name in expanded groups, showing the full URL on hover and opening it in a new window on click; tooltips now use `fixed` positioning so they are not clipped by the collapse animation's `overflow`.
- Improved the mobile heatmap: narrow screens (<768px) aggregate a day into eight 3-hour cells weighted by successful samples.
- Gave maintenance-period failures their own color: failed probes inside maintenance windows (latency chart / heatmap) and services under maintenance are shown in blue, distinct from real failures in red.

#### Fixed

- Fixed the response-time heatmap color scale by using a relative scale with an absolute floor, so services with average latency below 200ms are no longer rendered orange.

#### Other changes

- Updated the API and database documentation and synced the README.

## [0.1.10] - 2026-09-19

#### 新增功能

- 新增 HTTPS 证书到期监控：自动记录证书到期时间，剩余不足 30 / 7 天时分级告警。
- 新增 HTTP 探测高级匹配：支持自定义请求方法、请求头与请求体，以及期望状态码（`200` / `200,301` / `200-299` / `2xx` 组合）与期望响应关键字，可识别「返回 200 但内容是错误页」；请求头与请求体作为敏感信息不回显，留空即保持原值；新增单次探测超时配置（默认 10 秒，上限 300 秒）。
- 新增告警静默：支持按服务设置告警冷却窗口与免打扰时段；免打扰期间 webhook 照常推送，邮件（含订阅通知）被抑制，critical 级别告警仍会发送。
- 新增告警升级：事件长时间无人确认时按升级时限再次通知，可配置重复提醒间隔或只升级一次；事件支持人工确认与取消确认，取消后重置升级计数，确认人不会出现在公开接口。
- 新增通知模板自定义：异常 / 恢复 / 维护提醒 / 证书到期 / 告警升级五类通知的主题与正文可在后台自定义，支持 `{{service}}` 等变量，邮件与 webhook 共用渲染结果。
- 新增服务分组（服务聚合）：可把多个服务放进同一分组，公开首页融合成一个条目展示（状态取最严重，可用率与延迟按探测次数加权），展开可查看各服务明细。
- 新增响应时间热力图：按「日期 × 小时」在 SQL 中聚合，公开端与管理端服务详情页展示。
- 新增公开状态页订阅者自助管理：邮件底部带签名退订链接，可退订或修改订阅服务，并新增对应接口与退订页面。
- 新增状态徽章：`GET /badge/:hash.svg` 返回 shields.io 风格 SVG，可嵌入 README / 文档站。
- 新增周报摘要：按选定星期发送过去 7 天摘要并附环比，可自动发送邮件。
- 新增事件事后复盘：可填写根因、处理措施与文档链接，并逐事件选择是否对外公开。
- 新增管理后台国际化：管理端页面全部支持中 / 英文切换，后台顶部提供语言切换入口。
- 新增 API 密钥只读 / 读写权限范围与每分钟限流；删除服务、导入数据、修改管理员密码等高危操作仅允许会话登录调用。
- 新增 `MAX_PROBE_CONCURRENCY` 单轮探测最大并发与 `MAINTENANCE_REMIND_MINUTES` 维护提前提醒配置，并支持用 `PORT` 环境变量覆盖端口。

#### 体验优化

- 通知管理页新增二级分类导航：按基础配置 / 通道配置 / 报表与模板分组，一次只展示一类设置。
- 统一探测成功判定：心跳统计、每日统计、延迟分桶、热力图与延迟分位数共用同一口径，监控日志接口返回 `isSuccess`。
- Webhook 通知支持选择订阅事件（异常 / 恢复 / 维护 / 证书到期）并配置签名密钥。
- 新增优雅停机：收到 `SIGINT` / `SIGTERM` 时先停止接收新连接，等待在途请求结束，再停止检查器并关闭数据库。

#### 问题修复

- 修复切换通知面板时内容不显示的问题。
- 修复探测任务启用开关圆点不移动的问题（`translate-x-4.5` 不是有效的 Tailwind 尺寸）。

#### 其他变更

- 清理无引用的历史文件：`views/Dashboard.vue`、`views/Login.vue`、`layouts/AdminLayout.vue`、`components/Sidebar.vue`、`components/TopBar.vue`。
- 更新 API 与数据表文档，同步 README 功能说明，并新增后端开发说明。
- 统一换行符为 LF（`.gitattributes`），并在发布工作流中加入 `gofmt` 检查。

### English

#### Added

- Added HTTPS certificate expiry monitoring: certificate expiry dates are recorded automatically and alerts are sent at the 30-day and 7-day thresholds.
- Added advanced HTTP probe matching: custom request method, headers, and body, plus expected status codes (`200` / `200,301` / `200-299` / `2xx` combinations) and an expected response keyword to catch 200 responses that are actually error pages; request headers and bodies are treated as sensitive and not echoed back, and leaving them blank keeps the existing value; added a per-probe timeout setting (10 seconds by default, max 300 seconds).
- Added alert silencing: a per-service alert cooldown window and quiet hours; during quiet hours webhooks are still sent while emails (including subscriber notifications) are suppressed, and critical alerts still get through.
- Added alert escalation: incidents unacknowledged for a configurable time trigger another notification, with a configurable repeat interval or one-time escalation; incidents can be acknowledged and unacknowledged manually, and unacknowledging resets the escalation count without exposing the acknowledger in public APIs.
- Added customizable notification templates: subjects and bodies for alert, recovery, maintenance reminder, certificate expiry, and escalation notifications can be customized in the admin panel, with variables such as `{{service}}`, and email and webhooks share the same rendered output.
- Added service groups (service aggregation): multiple services can be placed in one group and shown as a single combined entry on the homepage (worst status, uptime and latency weighted by probe count), expandable to show each service.
- Added a response-time heatmap aggregated by date × hour in SQL, shown on public and admin service detail pages.
- Added self-service management for public status page subscribers: email footers include signed unsubscribe links, and subscribers can unsubscribe or change subscribed services through the new API and unsubscribe page.
- Added status badges: `GET /badge/:hash.svg` returns a shields.io-style SVG for embedding in READMEs and docs sites.
- Added weekly report summaries: a digest of the past 7 days with week-over-week comparison, sent on a chosen weekday and optionally by email.
- Added incident postmortems: root cause, resolution steps, and a document link, with a per-incident choice of whether to make them public.
- Added admin panel localization: all admin pages support Chinese/English switching with a language switcher in the admin top bar.
- Added API key read/write scopes and per-minute rate limits; high-risk operations such as deleting services, importing data, and changing the admin password require a session login.
- Added the `MAX_PROBE_CONCURRENCY` probe concurrency limit and `MAINTENANCE_REMIND_MINUTES` maintenance reminder lead time, and allowed `PORT` to be overridden by environment variable.

#### Improved

- Added secondary category navigation to the notification management page (basic / channel / reports and templates), showing one group at a time.
- Unified probe success evaluation: heartbeat stats, daily stats, latency buckets, heatmaps, and latency percentiles now share the same rule, and the monitoring log API returns `isSuccess`.
- Webhook notifications now support selecting subscribed events (down / up / maintenance / certificate expiry) and setting a signing secret.
- Added graceful shutdown: on `SIGINT` / `SIGTERM`, stop accepting new connections, wait for in-flight requests, then stop the checker and close the database.

#### Fixed

- Fixed notification panel switches showing no content when switching panels.
- Fixed the probe task enabled toggle dot not moving (`translate-x-4.5` is not a valid Tailwind size).

#### Other changes

- Removed unused legacy files: `views/Dashboard.vue`, `views/Login.vue`, `layouts/AdminLayout.vue`, `components/Sidebar.vue`, `components/TopBar.vue`.
- Updated the API and database documentation, synced the README feature list, and added backend development documentation.
- Normalized line endings to LF (`.gitattributes`) and added a `gofmt` check to the release workflow.

## [0.1.9] - 2026-09-18

#### 新增功能

- 新增 Webhook 通知：支持 Slack / Discord / Telegram / 通用渠道，通用渠道提供 `X-LumiPulse-Signature`（HMAC-SHA256，签名覆盖时间戳与请求体），并在通知管理页提供发送测试。
- 新增延迟分位数：在 SQLite 中计算成功样本的 avg / p95 / p99 / max，公开与管理端服务详情页展示分位数卡片。
- 新增月度 SLA 报告：新增 `ServiceMonthly` 表，已结束月份在每日数据清理前固化，不受 `DAILY_RETENTION_DAYS` 限制；提供月报与趋势接口、管理端报告页，并支持每月自动发送报告邮件。
- 维护计划支持周期重复：支持按天 / 周 / 月重复与重复截止日期，窗口结束后自动推进到下一个窗口，可处理停机跨过多个窗口的情况。
- 新增国际化（中 / 英）：公开页支持语言切换并自动跟随浏览器，RSS 与邮件模板语言由 `LANG` 配置控制。
- 公开页分享优化：补充 OG / Twitter Card 元信息与 `theme-color`，新增服务端动态生成的 `robots.txt` 与 `sitemap.xml`。

#### 问题修复

- 修复深色模式首屏白屏闪烁问题。
- 修复事件详情页订阅源地址错误。

#### 其他变更

- 重构公开页，抽出共用的页头、页脚与订阅弹窗组件。
- 更新 API 与数据表文档。

### English

#### Added

- Added webhook notifications for Slack, Discord, Telegram, and generic channels; generic channels include an `X-LumiPulse-Signature` HMAC-SHA256 header covering the timestamp and request body, and the notification settings page can send a test.
- Added latency percentiles: avg / p95 / p99 / max are computed for successful samples in SQLite and shown as percentile cards on public and admin service detail pages.
- Added monthly SLA reports: a new `ServiceMonthly` table archives finished months before daily data cleanup so they are not affected by `DAILY_RETENTION_DAYS`; includes monthly report and trend APIs, an admin report page, and optional automatic monthly report emails.
- Maintenance plans can now repeat by day, week, or month with a repeat-until date; windows advance automatically when they end, including downtime that spans multiple windows.
- Added localization (Chinese/English): the public page has a language switch and follows the browser automatically, while RSS feeds and email templates follow the `LANG` config.
- Improved public page sharing with OG / Twitter Card metadata and `theme-color`, plus dynamically generated `robots.txt` and `sitemap.xml`.

#### Fixed

- Fixed the white flash on first paint in dark mode.
- Fixed the wrong subscription feed URL on the incident detail page.

#### Other changes

- Refactored the public pages to extract shared header, footer, and subscribe modal components.
- Updated the API and database documentation.

## [0.1.8] - 2026-09-16

#### 新增功能

- 公开页面改用随机 hash 访问：事件详情 `/incidents/:hash`，并新增可分享的服务详情页 `/services/:hash`，不再暴露自增 ID。
- 新增服务级 TLS 校验开关。
- 新增可配置的数据保留期（心跳与每日汇总）。
- 新增管理会话滑动续期。
- 新增接口 gzip 压缩。

#### 体验优化

- 延迟折线图改为平滑曲线与渐变面积，统一公开页卡片样式，修复多处被内联样式覆盖的 hover 效果。
- 性能优化：新增批量每日统计接口消除首页与管理端的 N+1 请求，延迟聚合下沉到 SQLite，探测改为按服务间隔有界并发。
- 稳定性增强：SQLite 启用 WAL 与 `busy_timeout`，公开总览缓存支持主动失效，HTTP Server 补充超时，设置项改为内存缓存。

#### 问题修复

- 修复维护计划编辑时间不同步的问题。
- 修复登录未校验用户名的问题。
- 修复服务详情响应时间与探测频率恒为 0 的问题。
- 修复 TCP 故障未计入延迟图的问题。

#### 其他变更

- 更新 API 与数据表文档。

### English

#### Added

- Public pages now use random hashes: incident details at `/incidents/:hash` and a new shareable service detail page at `/services/:hash`, so auto-increment IDs are no longer exposed.
- Added a per-service TLS verification switch.
- Added configurable data retention periods for heartbeats and daily summaries.
- Added sliding renewal of admin sessions.
- Added gzip compression for API responses.

#### Improved

- The latency chart now uses smooth curves with gradient fill, public page cards are unified, and hover effects that were overridden by inline styles are fixed.
- Performance: added batch daily-stats endpoints to remove N+1 requests on the homepage and admin panel, pushed latency aggregation down to SQLite, and bounded probe concurrency by service interval.
- Reliability: enabled SQLite WAL and `busy_timeout`, added active invalidation for the public summary cache, added HTTP server timeouts, and cached settings in memory.

#### Fixed

- Fixed maintenance plan edit times being out of sync.
- Fixed login not validating the username.
- Fixed service detail response time and probe interval always showing 0.
- Fixed TCP failures not appearing in the latency chart.

#### Other changes

- Updated the API and database documentation.

## [0.1.7] - 2026-05-31

#### 新增功能

- 新增服务器管理与探测任务管理：可将服务关联到服务器并配置探测任务的触发阈值与启停，服务创建时自动创建默认探测任务；同一服务器下的事件支持自动合并。
- 新增事件合并与拆分，支持父子事件关系。
- 新增系统数据导出 / 导入，支持完整数据备份。
- 新增公开事件详情页与 RSS / Atom 订阅源，首页事件与服务矩阵可跳转到事件详情。
- 新增公开页「订阅更新」弹窗，支持邮件订阅（可按服务筛选）与 RSS / Atom 链接复制。
- 新增订阅功能开关（邮箱 / RSS / Atom）与邮件订阅配置校验，并扩展系统设置项。

#### 体验优化

- 服务矩阵悬浮提示可显示当天异常事件并支持点击跳转事件详情。

#### 其他变更

- 统一后端日志系统。
- 更新 API 与数据表文档。

### English

#### Added

- Added server and probe task management: services can be associated with servers, probe tasks can configure failure thresholds and be enabled or disabled, new services get a default probe task, and incidents under the same server can be auto-merged.
- Added incident merge and split with parent-child relationships.
- Added system data export/import for full backups.
- Added a public incident detail page and RSS/Atom feeds; incidents on the homepage and the service matrix link to incident details.
- Added a Subscribe for updates modal on the public page, with email subscription filtered by service and RSS/Atom link copying.
- Added subscription feature switches (email / RSS / Atom), email subscription validation, and additional system settings.

#### Improved

- The service matrix tooltip now shows the day's incidents and links to incident details.

#### Other changes

- Unified backend logging.
- Updated the API and database documentation.

## [0.1.6] - 2026-05-28

#### 新增功能

- 主题模式新增「跟随系统」，支持在浅色 / 深色 / 跟随系统之间循环切换。

#### 体验优化

- 首页样式更新并统一颜色规范，主题改为基于 CSS 变量的动态主题系统，为矩阵单元格与模态框关闭按钮添加平滑过渡动画。
- 管理后台整体调整为简约风格，并引入自定义下拉选择组件。

### English

#### Added

- Added a Follow system theme mode, cycling between light, dark, and follow-system.

#### Improved

- Refreshed the homepage style and unified colors; themes now use a dynamic CSS variable system, with smooth transitions for matrix cells and modal close buttons.
- Restyled the admin panel in a minimal style and introduced a custom select component.

## [0.1.5] - 2026-05-24

#### 体验优化

- 服务延迟数据改为按 5 分钟聚合返回，减小接口体积；延迟图表按探测状态着色，并更新坐标轴计算与悬停提示。

#### 其他变更

- 更新 API 与数据表文档，补充延迟接口说明。

### English

#### Improved

- Service latency data is now returned in 5-minute buckets to reduce payload size; the latency chart is colored by probe status with updated axis calculation and hover tooltips.

#### Other changes

- Updated the API and database documentation with details for the latency endpoint.

## [0.1.4] - 2026-05-23

#### 新增功能

- 新增事件更新的编辑与删除功能。
- 新增服务延迟轻量数据接口、公开服务详情页、管理端服务详情页与事件详情页，展示延迟图表与历史矩阵。
- 管理面板统计新增最近 30 天事件总数与已解决数。

#### 其他变更

- 新增高清 logo 图片资源（`doc/images/logo.png`、`frontend/public/assets/logo.png`）。

### English

#### Added

- Added editing and deleting of incident updates.
- Added a lightweight service latency endpoint, a public service detail page, an admin service detail page, and an admin incident detail page with latency charts and history matrices.
- Added recent incident totals and resolved counts for the last 30 days to the admin dashboard stats.

#### Other changes

- Added high-resolution logo assets (`doc/images/logo.png`, `frontend/public/assets/logo.png`).

## [0.1.3] - 2026-05-20

#### 新增功能

- 新增公开邮件订阅（`POST /api/v1/subscribe`）与管理员订阅者管理（列表 / 删除）。
- 新增健康检查端点 `/api/v1/health`。
- 支持通过 `INSECURE_SKIP_VERIFY` 全局跳过 TLS 证书校验。
- 新增审计日志记录管理端关键操作。

#### 体验优化

- 服务维护期间跳过故障检测与自动事件创建。
- 新增批量查询接口（批量每日统计、批量事件更新）与公开总览缓存，提升首页加载性能。
- 优化前端分页与搜索，并增强前后端表单校验。

#### 其他变更

- 重构事件创建与解决逻辑。
- 更新 API 文档，补充批量查询与订阅接口。

### English

#### Added

- Added public email subscription (`POST /api/v1/subscribe`) and admin subscriber management (list / delete).
- Added a health check endpoint `/api/v1/health`.
- Added a global `INSECURE_SKIP_VERIFY` option to skip TLS certificate verification.
- Added audit logging for key admin actions.

#### Improved

- Failure detection and automatic incident creation are skipped while a service is under maintenance.
- Added batch query endpoints (batch daily stats and batch incident updates) and a public summary cache to improve homepage performance.
- Improved frontend pagination/search and strengthened form validation on both client and server.

#### Other changes

- Refactored incident creation and resolution logic.
- Updated the API documentation with the batch query and subscription endpoints.

## [0.1.2] - 2026-05-20

#### 新增功能

- 新增服务拖拽排序与上下移动按钮，并提供批量排序接口。
- 新增表单未保存更改提示，关闭前会将草稿暂存到本地存储。
- 首页事件显示受影响服务名称与维护中状态标识。
- 服务矩阵在线率支持颜色渐变显示。
- 服务处于维护期间时不再自动创建故障事件。
- 维护计划支持按时间自动切换「进行中 / 已完成」状态。

#### 问题修复

- 修复 CST 时区时间显示格式化问题，维护计划时间统一按北京时间保存与展示。

### English

#### Added

- Added drag-and-drop service ordering with up/down buttons and a batch reorder API.
- Added unsaved-changes prompts with local draft persistence before closing forms.
- The homepage incident list now shows affected service names and maintenance status.
- Uptime in the service matrix now uses a color gradient.
- Services under maintenance no longer auto-create failure incidents.
- Maintenance plans now automatically switch between in progress and completed based on time.

#### Fixed

- Fixed CST timezone formatting; maintenance plan times are now saved and displayed in Beijing time.

## [0.1.1] - 2026-05-10

#### 体验优化

- 首次设置页面增加实时表单校验（用户名、密码与确认密码），未通过校验前禁用提交。

#### 问题修复

- 修复 Release 工作流生成的发布名称重复带「Release 」前缀的问题。

#### 其他变更

- README 新增 Docker 与二进制文件部署文档。
- 开发环境 Vite 代理端口调整为 3000。

### English

#### Improved

- Added live form validation to the initial setup page (username, password, confirm password) and disabled submit until valid.

#### Fixed

- Fixed the release workflow publishing release titles with a duplicated "Release " prefix.

#### Other changes

- Added Docker and binary deployment documentation to the README.
- Aligned the Vite dev proxy port to 3000.

## [0.1.0] - 2026-05-10

#### 新增功能

- 首个版本发布：支持 HTTP、TCP、Ping 三种服务监控类型，可自定义检查间隔。
- 公共状态页实时展示服务运行状况与 90 天在线率矩阵。
- 故障事件管理：创建事件与进度更新、划分影响等级，并自动关联服务状态。
- 维护计划管理与维护预告展示。
- 深色模式支持，偏好持久化存储。
- 支持会话 Token 与 API 密钥两种管理端认证方式，首次启动提供设置向导（默认账号 `lumi`，首次进入需修改用户名和密码）。
- 支持 SMTP 邮件通知与测试邮件发送。
- 监控日志查看，支持按服务和状态筛选。

#### 其他变更

- 提供 Docker 部署（`docker-compose.yml`、Dockerfile）与 GitHub Actions 自动发布工作流。
- 补充 README、API 文档与数据库设计文档。

### English

#### Added

- Initial release: HTTP, TCP, and Ping service monitoring with configurable check intervals.
- Public status page showing live service status and a 90-day uptime matrix.
- Incident management: create incidents, post updates, assign impact levels, and link incidents to service status automatically.
- Maintenance plan management and upcoming maintenance notices.
- Dark mode preference with persistence.
- Session token and API key authentication, plus a first-run setup wizard (default account `lumi`, credentials must be changed on first login).
- SMTP email notifications with a test email.
- Monitoring logs filterable by service and status.

#### Other changes

- Docker deployment (`docker-compose.yml`, Dockerfile) and GitHub Actions release workflows.
- Added README, API documentation, and database design documentation.
