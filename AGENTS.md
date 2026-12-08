# Agent.md

本文件用于整理当前项目需求、架构约定与维护注意事项，方便后续由开发者或 AI Agent 继续维护。

## 项目概览

- 项目类型：前后端分离的 DNS 管理系统。
- 后端：Go 1.24、Gin、JWT、SQLite/libSQL。
- 前端：React 19、React Router v7、Vite 7。
- 默认部署形态：Docker Compose，前端 Nginx 反向代理 `/api` 到后端。
- 核心用途：统一管理多个 DNS 服务商账号、域名、DNS 记录，并提供域名续期提醒、DDNS、ACME DNS-01、Cloudflare 优选、DNSHE 管理、WHOIS 查询等能力。

## 目录结构

- `backend/`
  - Go 后端服务。
  - `main.go`：注册服务商、初始化数据库/服务/路由、启动定时任务。
  - `config/`：环境变量配置。
  - `database/`：数据库初始化、表结构、迁移。
  - `models/`：请求/响应/数据库模型。
  - `handler/`：Gin HTTP handler。
  - `service/`：业务逻辑层。
  - `provider/`：各 DNS 服务商适配器。
- `frontend/`
  - React 前端。
  - `src/App.jsx`：路由入口。
  - `src/api.js`：API 封装。
  - `src/pages/`：页面组件。
  - `src/components/`：通用组件和布局。
  - `src/locales/`：中英文文案。
- `doc/`
  - 各服务商/API 的补充文档。
- 根目录文档
  - `README.md`、`DDNS_API.md`、`DOCKER_DEPLOYMENT.md`、`DOMAIN_REFRESH_IMPLEMENTATION.md`、`TROUBLESHOOTING.md` 等。

## 运行与部署需求

### 后端环境变量

- `SERVER_PORT`：服务端口，默认 `8080`。
- `JWT_SECRET`：JWT 密钥，生产环境必须修改，默认值不安全。
- `DB_TYPE`：数据库类型，`sqlite` 或 `libsql`，默认 `sqlite`。
- `DB_PATH`：SQLite 文件路径，默认 `dns-mng.db`，Docker 中通常为 `/data/dns-mng.db`。
- `DB_URL`、`DB_AUTH_TOKEN`：libSQL/Turso 使用。

### Docker 部署

- 根目录 `docker-compose.yaml`
  - 同时启动 backend 和 frontend。
  - backend 暴露 `8080`。
  - frontend 暴露 `80`。
  - 数据卷 `dns-data` 挂载到 `/data`。
  - Docker Hub 稳定标签提供 `linux/amd64` 与 `linux/arm64` manifest，Compose 不固定 `platform`，Docker 会自动选择当前主机架构。
- `backend/docker-compose.yaml`
  - 仅后端部署配置，适合 Dokploy 等场景。
  - 支持 `DB_TYPE=libsql`、`DB_URL`、`DB_AUTH_TOKEN`。
- `.github/workflows/docker-publish.yml` 与 `build-and-push.*`
  - 使用 Docker Buildx 发布 `linux/amd64,linux/arm64` 多架构镜像。
  - 后端 Dockerfile 使用 BuildKit 的 `TARGETOS` / `TARGETARCH` 交叉编译纯 Go 二进制。

### 前端代理与生产 Nginx

- `frontend/vite.config.js` 将开发环境 `/api` 代理到 `http://localhost:8080`。
- `frontend/nginx.conf` 将生产环境 `/api` 代理到 Docker 网络中的 `backend:8080`，并配置 SPA fallback。

## 认证与用户行为

- 登录使用 JWT，token 有效期 7 天。
- 首次登录不存在用户时会自动注册用户。
- 显式注册接口：`POST /api/auth/register`。
- ACME Basic Auth 不会自动创建用户，必须先通过系统登录创建账号。
- 密码使用 bcrypt 存储。
- 敏感信息包括但不限于：服务商 API key、SMTP 密码、DDNS token、WHOIS API key、备份内容。维护时不要写入日志，不要在错误信息中泄露。

## 后端 API 与功能模块

### 服务商管理

服务商统一实现 `DNSProvider` 接口：

- `ListDomains`
- `GetDomain`
- `ListRecords`
- `CreateRecord`
- `UpdateRecord`
- `DeleteRecord`

当前已注册服务商及相关文档：

| 服务商 | Provider ID | 相关文档 |
| --- | --- | --- |
| Dynu | `dynu` | [`doc/DYNU_OPTIMIZATION.md`](doc/DYNU_OPTIMIZATION.md) |
| 腾讯云 DNSPod | `tencentcloud` | [`doc/TENCENTCLOUD_GUIDE.md`](doc/TENCENTCLOUD_GUIDE.md)、[`doc/TESTING_TENCENTCLOUD.md`](doc/TESTING_TENCENTCLOUD.md) |
| 阿里云 | `aliyun` | 暂无专用文档，维护时参考 `backend/provider/aliyun/` 实现 |
| 华为云 | `huaweicloud` | 暂无专用文档，维护时参考 `backend/provider/huaweicloud/` 实现 |
| Cloudflare | `cloudflare` | 暂无专用供应商文档，Cloudflare 优选逻辑参考 `backend/service/cf_optimize_service.go` |
| NDJP NET | `ndjp` | [`doc/NDJP.json`](doc/NDJP.json) |
| deSEC | `desec` | 暂无专用文档，维护时参考 `backend/provider/desec/` 实现 |
| DNSHE | `dnshe` | [`doc/dnshe_API.md`](doc/dnshe_API.md) |
| Hurricane Electric | `hurricane` | [`doc/hurricane.md`](doc/hurricane.md) |
| IPv64 | `ipv64` | [`doc/IPv64.md`](doc/IPv64.md)、[`doc/ipv64_README.md`](doc/ipv64_README.md) |
| VPS8 | `vps8` | [`doc/VPS8 DNS OpenAPI.md`](doc/VPS8%20DNS%20OpenAPI.md) |

供应商文档索引见 [`doc/README.md`](doc/README.md)。

Cloudflare 维护注意：`backend/provider/cloudflare/client.go` 的 `ListZones` 必须处理 `/zones` 分页，避免只拉取第一页导致“所有域名刷新”误判后续页域名不存在并提示隐藏本地缓存。

新增服务商时：

1. 在 `backend/provider/<name>` 下实现 provider。
2. 确保实现 `backend/provider/provider.go` 的 `DNSProvider` 接口。
3. 在 `backend/main.go` 中 `provider.Register(...)`。
4. 同步更新前端账号创建页面和中英文文案。

### 账号与 DNS 管理

账号 CRUD：

- `GET /api/accounts`
- `POST /api/accounts`
- `PUT /api/accounts/:id`
- `DELETE /api/accounts/:id`
- `GET /api/accounts/options`：仅返回 `{ id, name, provider_type }`，供前端下拉选择使用；该响应会被 `APILogger` 落库，因此不得包含 `api_key`。需要展示/复制 API Key 的账户管理页仍使用 `GET /api/accounts`。

域名/记录：

- `GET /api/domains`
- `GET /api/domains/refresh`
- `GET /api/accounts/:id/domains`
- `GET /api/accounts/:id/domains/refresh`
- `GET /api/accounts/:id/domains/:domainId/records`
- `POST /api/accounts/:id/domains/:domainId/records`
- `PUT /api/accounts/:id/domains/:domainId/records/:recordId`
- `DELETE /api/accounts/:id/domains/:domainId/records/:recordId`

维护要求：

- `DNSService` 优先读取域名缓存；缓存为空或刷新时访问服务商。
- 多账号刷新使用 goroutine 并发拉取。
- 单个账号刷新失败不应阻塞整体结果。

### 域名缓存、续期信息与软删除

`domain_cache` 保存：

- 域名 ID、域名名称、账号 ID。
- 手动维护的续期日期 `renewal_date`。
- 续费链接 `renewal_url`。
- 软删除标记 `deleted_at`。
- `last_sync_at`、`provider_updated_on`。
- `uses_dnshe_dns`：解析归属标记，DNSHE 与 IPv64 共用（历史列名）；`false` 表示域名已委派到第三方解析。

刷新逻辑：

- 如果服务商中不再存在某域名，刷新接口会返回 `domains_to_delete`，前端提示用户确认软删除。
- 已软删除域名不显示在域名列表，也不参与到期通知。
- 如果软删除域名重新出现在服务商数据中，需要支持自动恢复。
- 当前已移除 `renewal_manual` 锁定字段；服务商返回空续期信息时应保留缓存值。

### DDNS

公开 DuckDNS 兼容接口：

- `GET /api/ddns/update`

参数：

- `domains`：必填，逗号分隔。
- `token`：必填，用户级 token。
- `ip`：可选 IPv4，不传则使用客户端 IP。
- `ipv6`：可选 IPv6。

Token 管理：

- `GET /api/ddns-token`
- `PUT /api/ddns-token`
- `DELETE /api/ddns-token`

行为要求：

- 每个用户一个 DDNS token。
- token 可更新该用户所有账号下的所有域名。
- 只自动更新已有 A/AAAA 记录，不创建新记录。
- 返回 DuckDNS 风格纯文本：成功 `OK`，失败 `KO`。

### ACME DNS-01

对外接口使用 HTTP Basic Auth，账号密码为系统用户。

路由：

- `POST /api/acme/dns01/present`
- `POST /api/acme/dns01/cleanup`

用途与要求：

- 用于 lego 或脚本自动签发证书时创建/清理 TXT 记录。
- ACME Basic Auth 使用 `VerifyCredentials`，不会自动注册用户。

### 到期通知与邮件

需求：

- 每个域名可配置提前通知天数和是否启用。
- 每个域名的通知配置存放在独立表 `notification_settings`（`enabled INTEGER NOT NULL DEFAULT 1`、`days_before INTEGER NOT NULL DEFAULT 30`），与 `domain_cache` 分离；`domain_cache` 不含通知字段。
- 邮件配置为用户级 SMTP 配置。
- 定时任务每天 09:00 执行：
  - 域名到期提醒。
  - DNSHE 自动续期。
- 定时任务日志写入 `scheduler_logs`。

到期通知应跳过：

- 未启用通知的域名。
- 未设置续期日期的域名。
- 已软删除的域名。
- 已过期域名。
- 当天已经通知过的域名。

通知写入约定（重要，修改前务必确认）：

- `models.UpdateDomainCacheRequest` 的 `NotifyDaysBefore` / `NotifyEnabled` 是指针字段（nil 表示“请求未提供”）。
- `DomainCacheService.UpsertCache` 仅当请求显式携带 `notify_days_before` 或 `notify_enabled` 时才写 `notification_settings`；两者都为 nil 时是 no-op。
- 所有自动路径（域名刷新、账号刷新、DNSHE 设置解析归属、DNSHE 一键解析到 Cloudflare）都不携带通知字段，因此不会改动域名已有的通知状态。
- 历史教训：提交 `38d8a00` 曾把“未提供通知字段”当作“显式关闭通知”，导致每次刷新都把全部域名的 `notification_settings.enabled` 置 0，到期提醒与站内消息全部停发。任何把通知字段改回非指针值类型、或在请求未提供时臆测用户意图的改动都会重现该问题。
- 删除账号时会同时清除该账号下的 `notification_settings`，避免孤立配置被同 ID 域名复用。
- 回归测试：`backend/service/notification_settings_test.go` 覆盖「刷新不修改通知状态」「显式开关仍然生效」「刷新不会给新域名自动建通知行」三条路径。

注意：当前 `scheduler_service.go` 实现是计算下一个 09:00 并等待，后端启动不会立即执行定时检查；维护文档时需保持一致。
- 续费提醒发送后会自动同步写入站内消息中心 (`notification_messages`)，供前端顶部未读小红点及 `/messages` 消息中心查看。

### 消息中心

页面：`/messages`

后端路由：

- `GET /api/messages`：支持 `page`、`per_page`、`unread_only` 分页筛选。
- `GET /api/messages/unread-count`：获取当前用户未读消息数。
- `PUT /api/messages/:id/read`：单条标记已读。
- `PUT /api/messages/read-all`：全部标记已读。
- `DELETE /api/messages/:id`：删除单条消息。

数据库表：`notification_messages`
- 保存消息标题、内容、域名信息、到期日、剩余天数、续费链接、已读状态及已读时间。
- 前端入口在顶部导航栏右上角铃铛图标（带外边框与未读徽标，点击以弹窗展示，不占用左侧菜单栏）。

### 备份与恢复

路由：

- `POST /api/backup/export`：前端使用的导出接口，请求体 `{ "password": "..." }`，避免通过 query 传递备份密码。
- `GET /api/backup/export`：兼容旧用法。
- `POST /api/backup/import`

导出内容包括：

- 账号。
- 域名缓存、续期信息、软删除状态、同步时间与通知设置。
- DDNS token。
- 邮件配置。
- WHOIS 配置。
- DNSHE 自动续期配置。
- CF 优选配置。
- 后缀设置（`provider_zones`，导入时会同时写入 `provider_zone_seeds` 标记，避免导入后又被内置默认值补全）。

要求：

- 支持可选密码加密备份；明文备份允许导出，但前端必须强提醒其包含敏感信息。
- 导入支持 `overwrite` 控制覆盖或跳过。
- `/api/backup/export` 与 `/api/backup/import` 不写入 `api_call_logs`，避免备份内容、备份密码、API key、SMTP 密码、DDNS token、WHOIS API key 等敏感信息落库。
- 备份中包含敏感信息，下载、保存、日志处理要谨慎。

### Cloudflare 优选

页面：`/cf-optimize`

后端服务：`CFOptimizeService`

目标：一键配置 Cloudflare for SaaS/Custom Hostnames 相关 DNS 记录与回源。

要求：

- 账号必须是 Cloudflare provider。
- API Token 需要 DNS 编辑权限，以及 SSL/证书/Custom Hostnames 相关权限。
- 账户需开通 Cloudflare for SaaS。

会创建/更新：

- origin 回源记录，类型由 `origin_type` 决定：`A`（IPv4，默认）/ `AAAA`（IPv6）/ `CNAME`（回源到另一个域名），一律 `proxied=true`；`origin_ip` 字段复用为回源值（IP 或域名）。
- intermediate CNAME。
- 业务 CNAME。
- custom hostname。
- 可能的验证记录。

源站类型约束：

- `A` / `AAAA` 会按地址族校验，填错族（如 A 里填 IPv6）直接拒绝。
- `CNAME` 必须是合法域名，且不能等于 zone 顶点、`origin-*` 记录名或业务主机名，避免自环。
- 编辑时改类型视为“旧记录不可复用”：Cloudflare 记录类型不可变更，会先清 fallback origin、删旧记录再按新类型重建；改值时走原地 update。
- 旧库通过 `ALTER TABLE cf_optimize ADD COLUMN origin_type` 迁移，历史记录默认按 `A` 处理；备份导入时缺失该字段也回落为 `A`。

维护注意：部分失败时有回滚新建记录逻辑；修改此模块时要格外注意清理/回滚路径。

接入方式（两种，互斥）：

1. 同 zone 模式（默认）：业务主机名是所选 Cloudflare zone 的子域，业务 CNAME 与验证记录都通过 Cloudflare API 写入该 zone。
2. 外部域名模式：业务主机名属于**另一个供应商账号**下的域名（如 DNSPod、阿里云，也可以是同一 CF 账号的另一 zone）。此时：
   - 源站 `origin-*` 记录、fallback origin、intermediate CNAME、custom hostname 仍建在所选 Cloudflare zone 内（回源与证书由该 zone 承载）。
   - 业务 CNAME（指向 intermediate 记录）与归属/DCV 验证记录由 `backend/service/cf_optimize_attach.go` 通过 `provider.DNSProvider` 写入外部账号，记录名按 `relativeNodeName` 转成相对名（根记录用 `@`）。
   - 数据落在 `cf_optimize` 的 `attach_account_id` / `attach_domain_id` / `attach_domain_name` / `attach_validation_record_ids`，`cname_record_id` 存外部记录 ID。
   - 外部 `origin-*` 记录名使用 `sanitizeRecordLabel(主机名)` 派生前缀，避免与同 zone 模式冲突；外部主机名不在 SaaS zone 内，不能再走 `cleanSubdomain` 剥后缀，否则编辑时会误判记录名变化并反复重建。
   - 同名但类型不同的既有记录会直接报错，提示用户手动清理（CNAME 与 A/AAAA/TXT 互斥）；同名同类型则原地更新并复用记录 ID。
   - 删除配置时先按 attach 账号清理外部业务记录与验证记录，再清理 CF 侧 custom hostname / 中间记录 / 源站记录；attach 账号已不存在时跳过外部清理并记录日志。
   - 备份用 `attach_account_key`（provider::name）映射账号，导入时若映射不到账号则降级为同 zone 形态并清空外部字段与 `cname_record_id`，避免留下悬空引用。

自动路径复用约定：外部模式只在创建/编辑（中间记录名变化时）写外部记录，刷新状态只查 Cloudflare custom hostname，不触碰第三方 DNS。

### DNSHE 管理与自动续期

页面：`/dnshe`

功能：

- DNSHE 账号列表。
- 额度查询。
- 注册子域名。
- 删除子域名。
- 手动/自动续期。
- 配置域名是否使用 DNSHE 自身解析。
- 一键解析到 Cloudflare。

自动续期：

- 用户级配置：`enabled`、`days_before`、`last_run_at`。
- 定时任务每天 09:00 运行所有启用用户。
- 手动触发接口也存在。
- 永久域名或空续期日期会跳过。
- 当前注释明确“续期不检查额度”。

DNSHE 第三方解析域名处理：

- `uses_dnshe_dns=false` 的 DNSHE 域名在“所有域名”中会被过滤，避免与第三方服务商账号重复。
- DNSHE 缓存中的续期日期/续费链接可用于回填同名第三方域名。

后缀与 Cloudflare 能力：

- 注册子域名的 `rootdomain` 必须存在于当前用户的后缀设置（`provider_zones`，`provider_type=dnshe`），否则返回 `unsupported DNSHE root domain ...`。
- 一键解析到 Cloudflare 前会校验该后缀的 `supports_cloudflare`，未开启时直接报错且不创建 Cloudflare zone。
- 新建 NS 记录失败时会回滚本次已创建的 NS 记录，避免半完成状态。

### IPv64 管理

页面：`/ipv64`

后端路由（均在 `protected` 组）：

- `GET /api/ipv64/accounts`：当前用户的 IPv64 账户列表（响应前清空 `api_key`，避免写入 `api_call_logs`）。
- `GET /api/ipv64/accounts/:id/info`：套餐与用量（域名额度、24 小时更新次数、自有域名额度）。
- `GET /api/ipv64/accounts/:id/domains`：域名列表及解析归属标记。
- `POST /api/ipv64/accounts/:id/domains`：注册域名，请求体 `{ "name": "...", "zone": "..." }`。
- `DELETE /api/ipv64/accounts/:id/domains/:domainId`：删除域名（`:domainId` 即完整域名）。
- `PUT /api/ipv64/accounts/:id/domains/:domainId/resolution`：更新解析归属，请求体 `{ "uses_provider_dns": true }`。
- `POST /api/ipv64/accounts/:id/domains/:domainId/resolve-to-cloudflare`：委派到 Cloudflare，请求体 `{ "cloudflare_account_id": 1 }`。

功能：

- IPv64 账号列表与套餐/额度信息（含域名额度与自有域名额度）。
- 注册、删除免费二级域名（内置默认 19 种后缀，可在后缀设置中增删）。
- 配置域名是否使用 IPv64 自身解析。
- 一键解析到 Cloudflare：创建/复用 zone，先补建 Cloudflare nameserver 的 NS 记录（失败时回滚已创建的 NS），再清理旧的 apex NS 记录，最后把域名标记为第三方解析。

实现说明：

- 页面使用 IPv64 REST API v2（`https://ipv64.net/api/v2`，`backend/provider/ipv64/client_v2.go`）；通用 `DNSProvider` 仍使用旧版 `api.php`，两者互不影响。
- 注册域名限制：3-64 位小写字母/数字/连字符，不能以连字符开头或结尾；后缀必须已在本用户的后缀设置（`provider_zones`）中配置，内置默认列表常量 `IPv64DefaultZones` 仅用于首次灌入和兜底。
- 解析归属复用 `domain_cache.uses_dnshe_dns` 列存储（历史命名），IPv64 API 对外字段为 `uses_provider_dns`。
- `uses_dnshe_dns=false` 的 IPv64 域名同样从“所有域名”过滤，且不参与刷新时的 `domains_to_delete` 误判。
- 账户列表与域名相关接口不返回 `update_token`；页面不提供 token 轮换，避免敏感值落库到 `api_call_logs`。

### 后缀设置（DNSHE / IPv64 共用）

页面：`/provider-zones`（侧边栏「后缀设置」，位于 IPv64 之后）

后端路由（均在 `protected` 组）：

- `GET /api/provider-zones?provider=dnshe|ipv64`：返回当前用户该服务商的后缀列表；不传 `provider` 返回全部。
- `POST /api/provider-zones`：新增后缀，请求体 `{ "provider_type": "dnshe", "zone": "example.com", "supports_cloudflare": true }`。
- `PUT /api/provider-zones/:id`：更新后缀名和/或 Cloudflare 委派能力，字段均为可选。
- `DELETE /api/provider-zones/:id`：删除后缀配置（不影响服务商侧已注册域名）。

数据表：

- `provider_zones`：`user_id`、`provider_type`、`zone`、`supports_cloudflare`，`UNIQUE(user_id, provider_type, zone)`。
- `provider_zone_seeds`：`PRIMARY KEY(user_id, provider_type)`，记录该用户该服务商是否已灌入内置默认后缀；避免用户删空后缀后下次请求又被默认值复活。

行为约定：

- 后缀配置为用户级，不同用户互不影响；`SupportedZoneProviders = dnshe, ipv64`。
- 首次访问时按内置默认列表灌入：DNSHE 6 个后缀（均支持 CF 委派），IPv64 19 个后缀（仅 `ipv64.net`、`ipv64.de`、`home64.de` 支持 CF 委派）。
- 注册校验：`DNSHEService.RegisterSubdomain` 与 `IPv64Service.CreateDomain` 会拒绝未在 `provider_zones` 中配置的后缀；错误提示要求先到后缀设置添加。
- CF 委派校验：`DNSHEService.ResolveToCloudflare` 与 `IPv64Service.ResolveToCloudflare` 在创建 Cloudflare zone / NS 记录之前检查 `supports_cloudflare`，未开启时直接返回 `suffix %s is not configured to support Cloudflare delegation`，不会产生任何 Cloudflare 侧副作用。
- 前端在域名卡片上通过 `findZoneForDomain`（`frontend/src/utils/providerZones.js`，最长后缀匹配）判断该域名后缀是否支持 CF 委派，不支持时禁用「解析至 Cloudflare」按钮并提示 `resolveToCF.notSupported`。
- 后端 provider 服务在 `zoneService` 为 nil 时保留旧的白名单兜底（IPv64 走 `isIPv64DefaultZone`），便于单元测试或独立调用。
- 后缀相关错误统一使用 `service.ZoneConfigError` 类型，handler 通过 `zoneErrorStatus(err)` 映射为 HTTP 400（其他错误仍为 500），前端可直接展示原始错误信息。
- 后缀名只做格式校验（小写域名、至少两级），不会调用服务商接口校验后缀是否真实可用。
- 回归测试：`backend/service/provider_zone_service_test.go` 覆盖「首次访问灌入默认值」「删空后不会被重新灌入」「CRUD/能力校验/跨用户隔离」「最长后缀匹配」四条路径。

### WHOIS 查询

页面：`/whois`

后端路由：

- `GET /api/whois/config`
- `PUT /api/whois/config`
- `GET /api/whois/query?domain=...`

第三方服务：WhoisJSON.com

- Endpoint：`https://whoisjson.com/api/v1/whois`
- Authorization header：`TOKEN=<api_key>`

需求：

- API key 为用户级配置。
- 已移除 WHOIS enable/disable 开关；当前只要配置 API key 即可查询。
- 后端需兼容 WhoisJSON.com 返回字段类型不稳定的情况，例如 string、数组、bool、数字等。

注意：handler 注释与 service 注释存在轻微不一致：handler 注释说 `GetConfig` 返回 key cleared，service 实际说明和代码会返回明文 API key 给所属用户。后续维护应统一安全语义和注释。

### 日志

- API 调用日志：
  - 中间件 `APILogger` 记录已认证 API 请求。
  - 未登录/公开接口请求没有有效用户 ID，不写入 `api_call_logs`，避免 `user_id=0` 触发外键约束失败。
  - 表：`api_call_logs`。
- 登录日志：
  - 表：`login_logs`。
  - 字段包括 IP、UA、设备、状态、IP 地理位置等。
- 定时任务日志：
  - 表：`scheduler_logs`。
- 前端页面：`/logs`。
- SQLite 模式下数据库连接限制为单连接，主要用于避免异步 API 日志写入和页面读日志时出现 `database locked`。

## 数据库维护注意事项

- 数据库表在 `backend/database/database.go` 中通过 `CREATE TABLE IF NOT EXISTS` 和若干 `ALTER TABLE ADD COLUMN` 自动初始化/迁移。
- 已存在列的 `ALTER TABLE ADD COLUMN` 报错会被忽略。
- 其他建表/迁移错误会 `log.Fatalf` 终止服务。
- SQLite DSN 使用 WAL 和 busy timeout：`?_journal_mode=WAL&_busy_timeout=5000`。
- SQLite 模式：
  - `SetMaxOpenConns(1)`
  - `SetMaxIdleConns(1)`
- libSQL 模式：
  - 最大打开连接数 10。
  - 最大空闲连接数 5。
- `.env.example` 提到 Windows host build 会 fallback 到 sqlite；Turso/libSQL 建议用 Linux/Docker 镜像运行。
- 新增表 `provider_zones`（用户级后缀配置）与 `provider_zone_seeds`（默认后缀灌入标记），删除用户时随 `users` 级联清理。
- 仓库中存在 `dns-mng.db`、`backend/dns-mng.db` 和若干 `.exe` 构建产物，应避免误提交新的二进制或数据库文件。

## 前端页面与路由

主要路由：

- `/login`
- `/domains`
- `/dnshe`
- `/ipv64`
- `/provider-zones`
- `/accounts`
- `/accounts/:accountId/domains`
- `/accounts/:accountId/domains/:domainId/records`
- `/profile`
- `/logs`
- `/email-settings`
- `/backup`
- `/cf-optimize`
- `/whois`
- `/messages`

前端维护要求：

- `Layout.jsx` 管理侧边栏、主题切换、语言切换、用户设置、密码修改、移动端适配。
- 语言支持中文/英文，新增功能需同步更新：
  - `frontend/src/locales/zh.js`
  - `frontend/src/locales/en.js`
- 维护多语言文案时，需要检查是否已有可复用 key，避免新增重复语义或未使用的 locale 字段。
- 主题支持亮色、暗色、跟随系统。
- 多个页面使用 `fetchedRef` 防止 React StrictMode 下重复请求。
- 账户下域名管理页 `/accounts/:accountId/domains` 的顶部返回按钮应返回浏览器上一页，而不是固定跳转账户列表。
- DNS 记录页 `/accounts/:accountId/domains/:domainId/records` 的顶部返回按钮应返回浏览器上一页，而不是固定跳转域名列表。
- 新增页面需考虑移动端布局、暗色主题、401 自动跳转登录逻辑。
- `App.jsx` 对体积较大的页面（`DNSHE`、`IPv64`、`ProviderZones`）使用 `React.lazy` + `Suspense` 按需加载，避免主包超过 Vite 500 kB 警告阈值；新增类似页面时沿用该方式。

## 最近功能/变更线索

- 新增后缀设置页 `/provider-zones`
  - DNSHE 与 IPv64 共用，用户可增删后缀并配置每个后缀是否支持解析到 Cloudflare。
  - 注册域名与「解析至 Cloudflare」都按该配置校验；未配置的后缀无法注册，未开启 CF 的后缀无法委派。
  - 新增 `provider_zones`、`provider_zone_seeds` 表与 `/api/provider-zones` CRUD 路由。
- 新增 IPv64 独立管理页 `/ipv64`
  - 基于 IPv64 REST API v2 展示套餐/额度，支持注册、删除免费二级域名。
  - 支持解析归属切换与一键委派到 Cloudflare。
  - 通用 `DNSProvider` 仍走旧版 `api.php`。
- `c2d40e3 Remove WHOIS enable/disable toggle`
  - 移除 WHOIS 启用/禁用开关。
  - 涉及 `backend/database/database.go`、`backend/models/whois.go`、`backend/service/whois_service.go`、前端 WHOIS 页和中英文文案。
- `4a91353 Add WHOIS lookup feature with per-user API key config`
  - 新增 WHOIS 查询功能、用户级 API key 配置、前端页面和路由。
- `8ca6c36 Remove renewal_manual lock flag from domain cache`
  - 移除续期信息手动锁定字段。
- `2d5dd76 fix: don't use VipEndAt as domain renewal date`
  - 修正腾讯云域名续期日期字段来源。
- 更早提交集中在 DNSHE：
  - DNSHE 管理。
  - 自动续期。
  - Cloudflare 解析。
  - 第三方解析域名过滤。
  - 续期日期从 DNSHE 缓存回填。

## 通用开发维护约定

修改后端路由时，检查三处是否同步：

1. `backend/main.go`
2. `frontend/src/api.js`
3. 对应页面/文案

修改数据模型时，检查：

1. `backend/models/`
2. `backend/database/database.go`
3. service/handler 读写逻辑
4. 前端字段名

接口与安全约定：

- 新增需要登录的接口必须挂在 `protected` group 并使用 JWT middleware。
- 公开接口仅保留必要能力：
  - `/api/providers`
  - `/api/auth/*`
  - `/api/ddns/update`
  - `/api/acme/*`，但 ACME 有 Basic Auth。
- 所有敏感值不要输出到日志，包括：
  - provider API key
  - JWT
  - DDNS token
  - SMTP password
  - WHOIS API key
  - 备份明文内容

### UI与文本规范

- **严禁使用 Emoji 表情**：代码、UI 界面文本、日志输出、邮件模板等任何地方均不得出现 Emoji 表情符号（如 📊, ℹ️, 📋, 📧, 👤, ⚠, ⏱, 🔔, ✅ 等）。状态指示一律使用纯文本（如 `[OK]`, `[FAIL]`, `[WARN]`）或 Lucide 等 SVG 图标组件，保持界面风格专业严谨。

### Git 操作约定

- **严禁主动提交 Git**：除非用户在对话中明确发出提交指令（如明确说“提交”、“commit”），否则 Agent 绝对不得主动执行 `git commit` 或 `git push` 操作，所有代码变更默认保留在本地工作区等待用户指示。

### 代码审查（Code Review）要求

完成功能开发或变更后，交付给用户前必须执行 Code Review，重点自查以下维度：
1. **完整性与联调检查**：确认前后端字段名、路由路径、接口参数完全对应，无遗漏的未闭合逻辑或硬编码。
2. **文本与多语言规范**：
   - 全面排查并严禁任何 Emoji 表情符号，状态指示一律使用标准文本（如 `[OK]`, `[FAIL]`）或 Lucide SVG 图标；
   - 中英文国际化（`frontend/src/locales/zh.js` & `en.js`）必须同步新增或更新，不可遗留英文缺失或未汉化文案；
   - 避免在国际化文件中出现易被安全扫描器误报的明文字段（如将 UI 标签名称误判为硬编码凭据）。
3. **主题与自适应体验**：
   - 检查新组件在亮色模式（Light Mode）与暗色模式（Dark Mode）下的配色表现，严禁出现背景缺失导致白底白字或黑底黑字；
   - 确保在移动端（Mobile）视口下能正常显示与交互，弹窗及列表不发生越界或溢出。
4. **编译与运行保障**：
   - 后端必须通过 `go build ./...` 与 `go vet ./...`，无语法错误与未使用的引用；
   - 前端必须通过 `npm run build` 打包构建，无 TypeScript/JSX 语法与打包警告。
5. **安全与敏感数据**：严格排查日志输出与错误返回，确保 API Key、密码、Token、备份内容等绝不落盘日志、不暴露给未授权端点。

服务商适配注意：

- 涉及服务商 API 的改动要注意各 provider 的字段差异：
  - 域名 ID。
  - 根域/子域格式。
  - TTL 下限。
  - 记录启用状态。
  - TXT 值引号。
  - 续期日期字段。

DNSHE 特殊逻辑：

- 维护所有域名列表、缓存、续期时要保留：
  - `uses_dnshe_dns=false` 过滤。
  - DNSHE 续期信息向第三方同名域名回填。
  - 第三方解析域名不触发误删除。

SQLite 并发：

- SQLite 并发写入敏感。
- 新增异步写日志、批量更新或定时任务时，需要考虑锁竞争。

发布：

- Docker 发布由 GitHub Actions 构建并推送：
  - `jacyli/dns-mng:backend`
  - `jacyli/dns-mng:frontend`
  - tag 版本会额外推送 `backend-<version>`、`frontend-<version>`。

## 建议后续维护方式

- 新增需求时，优先补充到本文件对应模块。
- 后续如有业务逻辑、接口行为、数据结构、定时任务、缓存/同步策略、权限安全策略等逻辑改动，必须同步维护本文件，确保 Agent.md 与实际代码行为一致。
- 如果新增服务商、页面、数据库字段或公开接口，必须同时更新“维护约定”中提到的关联文件。
- 如果实际代码行为与历史文档不一致，以代码为准，并同步修正文档。
- 对可能造成外部变更的功能，例如删除 DNS 记录、Cloudflare 优选回滚、DNSHE 删除/续期，修改前应先确认交互和失败恢复路径。

## 本次整理参考的关键文件

- `README.md`
- `DDNS_API.md`
- `DOMAIN_REFRESH_IMPLEMENTATION.md`
- `backend/NOTIFICATION_GUIDE.md`
- `docker-compose.yaml`
- `backend/docker-compose.yaml`
- `backend/.env.example`
- `backend/go.mod`
- `backend/main.go`
- `backend/config/config.go`
- `backend/database/database.go`
- `backend/provider/provider.go`
- `backend/provider/registry.go`
- `backend/models/domain.go`
- `backend/models/account.go`
- `backend/service/user_service.go`
- `backend/service/dns_service.go`
- `backend/service/scheduler_service.go`
- `backend/service/dnshe_auto_renew_service.go`
- `backend/service/whois_service.go`
- `backend/service/backup_service.go`
- `backend/service/cf_optimize_service.go`
- `backend/handler/ddns_handler.go`
- `backend/handler/whois_handler.go`
- `frontend/package.json`
- `frontend/vite.config.js`
- `frontend/nginx.conf`
- `frontend/src/App.jsx`
- `frontend/src/api.js`
- `frontend/src/components/Layout.jsx`
- `frontend/src/pages/AllDomains.jsx`
- `frontend/src/pages/DNSHE.jsx`
- `.github/workflows/docker-publish.yml`
