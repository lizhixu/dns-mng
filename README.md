# DNS Manager

[中文](README.md) | [English](README_EN.md)

一个现代化的 DNS 记录管理系统，支持多个 DNS 服务提供商。

## 功能特性

- 🌐 **多提供商支持**：支持 Cloudflare、腾讯云 DNSPod、阿里云云解析 DNS、华为云云解析 DNS、Dynu、NDJP NET、deSEC、Hurricane Electric、IPv64、DNSHE、VPS8 等 DNS 服务提供商
- 🔐 **安全认证**：JWT 身份验证
- 🎨 **现代 UI**：Vercel 风格的简洁界面
- 🌓 **主题切换**：支持亮色/暗色/跟随系统三种模式
- 🌍 **多语言**：支持中文和英文
- 📱 **响应式设计**：适配各种屏幕尺寸
- 🐳 **Docker 支持**：一键部署，提供 amd64 与 ARM64 镜像
- 📊 **统计功能**：域名数量统计
- 🔍 **搜索过滤**：快速查找域名和记录
- 📝 **日志管理**：API 调用记录和定时任务日志
- 🔒 **ACME DNS-01 API**：提供对外调用接口，便于自动签发证书（HTTP Basic Auth）
- 🔄 **DDNS 支持**：DuckDNS 兼容的动态 DNS 更新 API
- ⚡ **CF 优选**：Cloudflare CDN 优选功能，一键配置 SaaS 回源
- 🔎 **WHOIS 查询**：集成 WhoisJSON.com，支持直接粘贴 URL 自动提取域名查询注册信息

## 技术栈

### 后端
- Go 1.24+
- Gin Web Framework
- SQLite / libSQL 数据库（默认本地 SQLite，可选 Turso 远程）
- JWT 认证

### 前端
- React 19
- React Router v7
- Vite 7
- Lucide Icons

## 快速开始

### 使用 Docker（推荐）

1. 克隆仓库：
```bash
git clone https://github.com/lizhixu/dns-mng.git
cd dns-mng
```

2. 启动服务：
```bash
chmod +x start.sh
./start.sh
```

3. 访问应用：
- 前端：http://localhost
- 后端 API：http://localhost:8080

4. 首次登录：
- 直接输入任意用户名和密码登录
- 系统会自动创建该账户

### 使用 Dokploy 部署

项目支持使用 [Dokploy](https://dokploy.com) 进行部署：

1. 在 Dokploy 中创建 Compose 服务
2. 配置 Git 仓库：`github.com/lizhixu/dns-mng.git`
3. 设置 Compose Path：`./backend/docker-compose.yaml`
4. 配置环境变量：
   ```
   DB_TYPE=libsql
   DB_URL=libsql://your-db.turso.io
   DB_AUTH_TOKEN=your-turso-auth-token
   ```
5. 部署服务

## ACME DNS-01 API（对外调用）

用于 ACME DNS-01（TXT 记录）自动验证，例如给 `lego` / 自定义脚本调用。

### 鉴权方式

使用 **HTTP Basic Auth**，用户名/密码就是系统登录账号密码。

> 注意：系统登录接口会在首次登录时自动创建账户；而 ACME API 不会自动创建用户，必须先在系统里登录一次创建该账号。

### 接口

- `POST /api/acme/dns01/present`
- `POST /api/acme/dns01/cleanup`

请求 JSON：

```json
{
  "fqdn": "_acme-challenge.example.com.",
  "value": "xxxxxx",
  "ttl": 300
}
```

### curl 示例

```bash
curl -u "your_user:your_pass" \
  -H "Content-Type: application/json" \
  -d '{"fqdn":"_acme-challenge.example.com.","value":"txt-value","ttl":300}' \
  http://localhost:8080/api/acme/dns01/present
```

```bash
curl -u "your_user:your_pass" \
  -H "Content-Type: application/json" \
  -d '{"fqdn":"_acme-challenge.example.com.","value":"txt-value"}' \
  http://localhost:8080/api/acme/dns01/cleanup
```

## DDNS API（动态 DNS）

用于动态 DNS 更新，兼容 DuckDNS API 格式，支持路由器和客户端自动更新 IP。

### 获取 Token

登录系统后，在 DDNS 设置页面创建或获取 Token。每个用户只有一个 Token，可更新该用户下所有账户的所有域名。

### API 端点

**更新接口**: `GET /api/ddns/update`

**参数**:
- `domains` (必需): 要更新的域名（逗号分隔）
- `token` (必需): DDNS token
- `ip` (可选): IPv4 地址，不提供则使用客户端 IP
- `ipv6` (可选): IPv6 地址

### 使用示例

```bash
# 使用客户端 IP 更新
curl "http://localhost:8080/api/ddns/update?domains=example.com&token=your-token"

# 指定 IP 更新
curl "http://localhost:8080/api/ddns/update?domains=example.com&token=your-token&ip=1.2.3.4"

# 同时更新多个域名
curl "http://localhost:8080/api/ddns/update?domains=example.com,sub.example.com&token=your-token"
```

### 路由器配置

在路由器 DDNS 设置中选择 DuckDNS 或自定义 URL：
- 域名：your-domain-name
- Token：your-ddns-token
- 更新 URL：`https://your-domain.com/api/ddns/update?domains=%s&token=%s&ip=%s`

详细的 DDNS API 文档请查看 [DDNS_API.md](DDNS_API.md)

详细的 Docker 部署说明请查看 [DOCKER_DEPLOYMENT.md](DOCKER_DEPLOYMENT.md)

### 手动部署

#### 后端

1. 安装依赖：
```bash
cd backend
go mod download
```

2. 运行：
```bash
go run main.go
```

#### 前端

1. 安装依赖：
```bash
cd frontend
npm install
```

2. 开发模式：
```bash
npm run dev
```

3. 生产构建：
```bash
npm run build
```

## 环境变量

创建 `.env` 文件：

```bash
# JWT 密钥（生产环境必须修改）
JWT_SECRET=your-secure-random-secret-key

# 数据库类型：sqlite（默认，本地文件）或 libsql（Turso / 远程 libSQL）
DB_TYPE=sqlite

# SQLite 模式：数据库路径
DB_PATH=dns-mng.db

# libSQL / Turso 模式（DB_TYPE=libsql 时使用）
# DB_URL=libsql://your-db.turso.io
# DB_AUTH_TOKEN=your-turso-auth-token
# （本地 libSQL 文件无需 token：DB_URL=file:/data/dns-mng.db）

# 服务器端口
SERVER_PORT=8080
```

### 使用 Turso 数据库

通过 `DB_TYPE=libsql` 切换到 Turso 或自建的远程 libSQL，便于多实例共享、云托管与备份。

1. 在 [Turso](https://turso.tech) 创建数据库，获取 `libsql://` 地址与 Auth Token。
2. 配置环境变量：
   ```bash
   DB_TYPE=libsql
   DB_URL=libsql://your-db.turso.io
   DB_AUTH_TOKEN=your-turso-auth-token
   ```
3. 启动服务，系统会自动建表（与本地 SQLite 表结构一致）。

> 说明：libSQL 驱动依赖预编译原生库，仅在 linux/darwin（amd64/arm64）+ CGO 环境下可用。Windows 本机构建仅支持 SQLite，连接 Turso 请使用 Docker 镜像。Turso 远程不支持 `VACUUM`，相关维护操作会自动跳过。

## 定时任务

系统包含自动化的域名到期通知定时任务：

### 执行时间
- **定时运行**：每天早上 9:00 自动执行
- **执行间隔**：每 24 小时一次
- **启动行为**：后端启动时只会计算并等待下一次 9:00 运行，不会立即执行检查

### 查看日志

启动后端服务后，控制台会显示下一次计划执行时间：

```bash
Starting domain expiry notification scheduler...
Next notification check scheduled at: 2026-04-10 09:00:00 (in 15h23m45s)
```

到达计划时间或手动触发后，会显示检查日志：

```bash
Checking for expiring domains...
Found 3 domain(s) that need notification
Sent notification for domain: example.com (expires in 15 days)
User 1: Notified about 2 domain(s): [example.com, test.com]
```

### 手动测试

如需立即执行一次检查，可在前端日志管理页面点击“手动执行检查”，或调用手动触发接口。

```bash
cd backend
go run main.go
```

或使用测试脚本：

```bash
# Windows
cd backend
test_notification.bat

# Linux/Mac
cd backend
chmod +x test_notification.sh
./test_notification.sh
```

### 修改执行时间

编辑 `backend/service/scheduler_service.go`，修改小时数（0-23）：

```go
nextRun := time.Date(now.Year(), now.Month(), now.Day(), 9, 0, 0, 0, now.Location())
// 将 9 改为你想要的小时数，例如 14 表示下午 2:00
```

详细的通知功能使用指南请查看 [backend/NOTIFICATION_GUIDE.md](backend/NOTIFICATION_GUIDE.md)

## 使用说明

### 1. 登录/注册

首次使用时，直接在登录页面输入用户名和密码：
- 如果用户不存在，系统会自动创建该账户
- 如果用户已存在，则验证密码登录

### 2. 添加 DNS 提供商账户

在"账户管理"页面添加你的 DNS 服务提供商账户：
- 输入账户名称
- 选择提供商
- 输入 API 密钥或 Token

### 3. 管理域名

- 在"所有域名"页面查看所有账户下的域名
- 支持搜索和过滤
- 显示域名数量统计
- 点击"管理记录"进入 DNS 记录管理

### 4. 管理 DNS 记录

- 添加、编辑、删除 DNS 记录
- 支持 A、AAAA、CNAME、MX、TXT、SPF、SRV 等记录类型
- 支持根域名记录（@）
- 支持记录启用/禁用（部分提供商）
- 显示记录状态和更新时间

### 5. CF 优选功能

在"CF 优选"页面配置 Cloudflare CDN 优选：
- 一键配置 SaaS 回源，自动创建所需 DNS 记录
- 支持自定义 CNAME 目标和中间网关前缀
- 自动验证 SSL 证书状态
- 点击域名可直接跳转到该域名的 DNS 记录页面

## 支持的 DNS 提供商

| 提供商 | 状态 | 特性 |
|--------|------|------|
| Cloudflare | ✅ | 全功能支持 |
| 腾讯云 DNSPod | ✅ | 支持记录启用/禁用 |
| 阿里云云解析 DNS | ✅ | 支持记录启用/禁用；域名列表仅含注册商 NS 已全部指向阿里云解析的域名（`DescribeDomainNs` → `AllAliDns`） |
| 华为云云解析 DNS | ✅ | 支持记录启用/禁用 |
| Dynu | ✅ | 免费动态 DNS |
| NDJP NET | ✅ | 日本 DNS 服务 |
| deSEC | ✅ | 免费开源，支持 DNSSEC |
| Hurricane Electric | ✅ | 免费 DNS，支持 DDNS |
| IPv64 | ✅ | 免费动态 DNS |
| DNSHE | ✅ | 免费域名服务 |
| VPS8 | ✅ | VPS8 DNS 服务 |

### API 认证说明

- **Cloudflare**: API Token（推荐）或 Global API Key
- **腾讯云 DNSPod**: SecretId,SecretKey（逗号分隔）
- **阿里云云解析 DNS**: `AccessKeyId,AccessKeySecret`（英文逗号分隔）。RAM 需具备云解析 DNS 只读/读写等权限，且能调用 `DescribeDomainNs`（用于判断注册商 NS 是否全部为阿里云分配）。**同步域名列表**时仅保留 `AllAliDns == true` 的域名；检测失败或仍为混合 NS 的域名不会出现在列表中。`GetDomain` 与记录的增删改按域名操作，不重复做上述列表过滤。
- **华为云云解析 DNS**: `AccessKeyId,SecretAccessKey`（必填，英文逗号分隔）；可选第三段 `ProjectId`（多项目账号）；可选 `RegionId`（如 `cn-south-1`，默认 `cn-north-4`）。若第三段为区域 ID 形态（如 `cn-` 开头）则视为区域而非项目。需 IAM 用户具备云解析 DNS 权限。MX 记录值由接口格式 `优先级 主机名` 与本系统「优先级 + 内容」字段互转。
- **Dynu**: API Key
- **NDJP NET**: Bearer Token
- **deSEC**: Token
- **Hurricane Electric**: 邮箱和密码
- **IPv64**: API Key
- **DNSHE**: API Key + API Secret
- **VPS8**: API Key

## 供应商接口文档

各 DNS 供应商的接口文档已归档到 [doc](doc/) 目录，包括：

- 各供应商 API 接口说明（IPv64、DNSHE、Hurricane Electric、VPS8、腾讯云、NDJP NET 等）
- 优化与实现说明

详见 [doc/README.md](doc/README.md)

## 添加新的 DNS 提供商

查看 [PROVIDER_GUIDE.md](PROVIDER_GUIDE.md) 了解如何添加新的 DNS 提供商支持。

## 开发

### 项目结构

```
.
├── backend/              # Go 后端
│   ├── config/          # 配置
│   ├── database/        # 数据库
│   ├── handler/         # HTTP 处理器
│   ├── middleware/      # 中间件
│   ├── models/          # 数据模型
│   ├── provider/        # DNS 提供商实现
│   │   ├── cloudflare/
│   │   ├── aliyun/
│   │   ├── huaweicloud/
│   │   ├── tencentcloud/
│   │   ├── dynu/
│   │   ├── ndjp/
│   │   ├── desec/
│   │   ├── hurricane/
│   │   ├── ipv64/
│   │   ├── dnshe/
│   │   └── vps8/
│   ├── service/         # 业务逻辑
│   └── docker-compose.yaml  # 后端独立 Docker 配置
├── frontend/            # React 前端
│   ├── src/
│   │   ├── components/  # 组件
│   │   ├── pages/       # 页面
│   │   ├── hooks/       # 自定义 Hooks
│   │   ├── locales/     # 国际化
│   │   └── ...
│   └── ...
└── docker-compose.yaml  # 完整 Docker 配置（前后端）
```

### 贡献指南

欢迎提交 Issue 和 Pull Request！

1. Fork 本仓库
2. 创建特性分支 (`git checkout -b feature/AmazingFeature`)
3. 提交更改 (`git commit -m 'Add some AmazingFeature'`)
4. 推送到分支 (`git push origin feature/AmazingFeature`)
5. 开启 Pull Request

## 许可证

MIT License

## 更新日志

### v0.0.4 (2026-08-01)

- ✨ 新增 WHOIS 查询功能，集成 WhoisJSON.com API，支持查询域名注册信息（注册商、创建/过期时间、联系人、状态、DNSSEC 等）
- 🔎 查询输入框支持粘贴完整 URL（`https://www.example.com/path`），自动提取裸主机名后查询
- 🔐 WHOIS API Key 在前端可预览/编辑（眼睛图标切换显隐），后端按用户存储，查询经后端代理调用

### v0.0.3 (2026-07-06)

- ✨ 新增 CF 优选功能，支持 Cloudflare CDN SaaS 回源一键配置
- 🔗 点击域名可直接跳转到 DNS 记录页面（所有域名、单账号域名、CF 优选页面）
- 🗑️ 优化删除逻辑：删除账号时自动清理关联的 CF 优选配置
- 🔒 CF 优选删除优化：SaaS 记录需要判断是否还有其他域名使用，避免误删

### v0.0.2 (2026-04-23)

- ✨ 新增 3 个 DNS 提供商：Hurricane Electric、IPv64、DNSHE
- 🔄 新增 DDNS 动态 DNS 功能，兼容 DuckDNS API
- ⬆️ 升级 React 到 v19
- ⬆️ 升级 React Router 到 v7
- ⬆️ 升级 Vite 到 v7
- 📝 完善文档和 API 说明

### v0.0.1 (2026-03-27)

- ✨ 支持 5 个 DNS 服务提供商
- 🎨 现代化 UI 设计
- 🌓 主题切换功能
- 🌍 中英文双语支持
- 📊 域名数量统计
- 📝 日志管理（API 调用和定时任务）
- 🔍 搜索和过滤功能
- 🐳 Docker 一键部署

查看 [OPTIMIZATION_NOTES.md](doc/OPTIMIZATION_NOTES.md) 了解详细的功能更新和优化。

## 链接

- GitHub: https://github.com/lizhixu/dns-mng
- Docker Hub: https://hub.docker.com/r/jacyli/dns-mng

## 致谢

感谢所有贡献者和使用者的支持！
