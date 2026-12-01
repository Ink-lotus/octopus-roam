<div align="center">

<img src="web/public/logo.svg" alt="Octopus Roam Logo" width="120" height="120">

### Octopus Roam

**为个人打造的简单、美观、优雅的 LLM API 聚合服务**

简体中文 | [English](README.md)

</div>

Octopus Roam 是从 [bestruirui/octopus](https://github.com/bestruirui/octopus) v0.13.6 的分叉。

本页特性与功能说明面向正在准备的 **v0.1.7**，当前正式版为 **v0.1.6**。下方 v0.1.7 安装示例须等该版本及配套产物公开后使用，并先核验哈希。

## ✨ 特性

### 本项目新增与增强

- 🔄 **Gemini 原生协议** — 支持内容生成、流式响应、函数调用和模型发现，并与 OpenAI Chat、Responses、Anthropic Messages 双向转换。
- 🛡️ **路由与健康保护** — 可配置固定间隔或指数退避，跨请求跟踪成员健康，支持恢复探测与故障转移模式下的手动切换。
- ⏱️ **三级冷却规则** — 根据上游错误码或关键词，对模型、单个 Key 或整个渠道设置冷却时间。
- 🚦 **渠道并发控制** — 按渠道限制并发，多个 Key 和分组共享请求队列。
- 🔃 **自动模型维护** — 按需启用定时刷新，跨页面共享批量刷新进度，并同步分组成员。
- 🎛️ **可视化模型过滤** — 用保留/排除条件与 AND/OR 组合筛选模型，也可编辑正则表达式。
- 🧩 **Codex 模型目录** — 按客户端版本提供官方模型元数据，并根据网关分组和 API Key 权限过滤。
- 🔔 **Webhook 通知** — 接收故障、恢复及规则冷却通知，支持自定义通知模板。
- 📁 **平台分类** — 手动组织模型分组，支持分类筛选、折叠与持久化保存。
- 🔐 **加密备份** — 使用独立口令导出和恢复配置数据，导入时检查引用完整性与配置冲突。
- 🪟 **Windows 原生管理** — 双击菜单启停服务，支持登录自启与原生更新助手。

### 保留的上游特性

- 🔀 **多渠道聚合** - 支持接入多个 LLM 供应商渠道，统一管理
- 🔄 **协议互转** - 支持 OpenAI Chat / OpenAI Responses / Anthropic 三种 API 格式互相转换
- 💰 **价格同步** - 自动更新模型价格
- 🔃 **模型同步** - 自动与渠道同步可用模型列表，省心省力
- 🛡️ **自动故障转移** - 上游渠道发生故障时自动切换到可用渠道
- 🔍 **请求全链路实时可视化** - 客户端发起请求后，即可在前端实时查看完整请求链路
- 📊 **数据统计** - 全面的请求统计、Token 消耗、费用追踪
- 🎨 **优雅界面** - 简洁美观的 Web 管理面板
- 📦 **轻量单文件部署** - 单个二进制文件即可运行，无需额外运行时依赖
- 🗄️ **数据库驱动** - 提供 SQLite、MySQL、PostgreSQL；正式支持目标使用 SQLite

## 支持范围

正式支持目标为 Windows amd64 原生程序 + SQLite，以及 Linux amd64 宿主上的 Docker Engine / amd64 镜像 + SQLite，包含 Compose。WSL2 / WSL Containers 为预期兼容环境。

Linux 原生程序、macOS、Android 和其他架构镜像为实验性构建；MySQL/PostgreSQL 保留功能与测试，仍在正式支持范围外。完整矩阵及各版本验收状态见[支持说明](docs/reference/support.md)，部署、备份与升级文档见[文档导航](docs/README.md)。

## 🚀 快速开始

下列示例统一使用 **v0.1.7**。安装前须确认这个准确版本已公开，按同一 Release 的清单核验 ZIP 哈希或镜像 digest；本说明不表示发布或实际产物验收已经完成。从 v0.1.0 升级时按[当前升级说明](docs/reference/upgrade-r1.md)操作，Windows 旧布局首次迁移需要同时手动更新 exe 和 cmd。

### 🐳 Linux amd64 / Docker Engine

在已安装 Docker Engine 的 Linux amd64 主机上，为全新实例选择 Linux 文件系统中的专用数据目录，并使用 v0.1.7 镜像启动：

```bash
mkdir ./octopus-roam-data
docker run --detach --name octopus-roam \
  --publish 127.0.0.1:8080:8080 \
  --volume "$(pwd)/octopus-roam-data:/app/data" \
  --env PUID="$(id -u)" --env PGID="$(id -g)" \
  ghcr.io/ink-lotus/octopus-roam:v0.1.7-amd64
```

数据保存在宿主目录。示例让应用使用当前 Linux 用户的 UID/GID，并仅在宿主回环地址 `http://127.0.0.1:8080` 提供访问；远程主机可通过 SSH 端口转发访问。首次登录后修改默认密码。已有部署按[升级与恢复步骤](docs/reference/upgrade-r1.md)操作，保留原数据和权限设置。

### Docker Compose

先将仓库 `docker-compose.yml` 中的 `/path/to/data` 替换为 Linux 专用数据目录的绝对路径。仅本机访问时，将端口映射改为 `127.0.0.1:8080:8080`；需要指定应用 UID/GID 时，在服务的 `environment` 中配置 `PUID` 和 `PGID`，当前镜像未设置时两者默认均为 `0`。

全新实例选择 Docker run 或 Compose 中的一种启动方式。Compose 文件要求显式的已发布标签，在其所在目录的 Linux shell 中运行：

```bash
export OCTOPUS_ROAM_VERSION='v0.1.7-amd64'
docker compose config --quiet
docker compose up -d
```

正式版本更新 `latest`，RC 不更新该标签。部署使用已发布的准确标签或已核对的 digest；替换已有容器时按[升级与备份说明](docs/reference/upgrade-r1.md)操作。WSL2 / WSL Containers 仍可作为预期兼容环境使用，宿主挂载、权限和网络差异不再单独作为发布必验项。


### 📦 从 Release 下载

从 [v0.1.7](https://github.com/Ink-lotus/octopus-roam/releases/tag/v0.1.7) 下载 [Windows amd64 ZIP](https://github.com/Ink-lotus/octopus-roam/releases/download/v0.1.7/octopus-roam-windows-amd64.zip)（其他平台 ZIP 为实验性）和 [SHA256SUMS](https://github.com/Ink-lotus/octopus-roam/releases/download/v0.1.7/SHA256SUMS)，核对哈希后完整解压到固定目录。同一 Release 提供[对应源码](https://github.com/Ink-lotus/octopus-roam/releases/download/v0.1.7/octopus-roam-source-v0.1.7.zip)、原始声明和重建说明。

**Windows：**双击 `octopus-roam.cmd`，输入序号即可操作，无需输入命令：

1. 启动服务。
2. 启动服务并添加开机自启。
3. 关闭服务。
4. 关闭服务并关闭开机自启。

首次启动自动创建配置和数据目录，默认管理地址为 `http://127.0.0.1:8080`；已有配置会继续使用。登录自启在当前 Windows 用户登录后生效。关闭菜单窗口后服务仍在后台运行；停止服务请选择 `3` 或 `4`。v0.1.7 使用单 cmd 入口和 exe 原生控制，登录自启通过计划任务实现。已发布的 v0.1.0 仍须保留 `windows` 支持文件；首次迁移到原生布局须同时手动更新 exe 和 cmd，见[迁移说明](docs/reference/local-deployment.md#从旧脚本布局迁移)。

**Linux / macOS 等原生实验性构建：**在解压目录运行；原生进程升级与恢复尚未完成正式验收：

```bash
./octopus-roam start
```

### 🛠️ 源码运行

**环境要求：**
- Go 1.27.3
- Node.js 24.18.0
- pnpm 11.15.1

以上为已审查的发布工具版本。源码校验和离线复建方法见同一 Release 的 `REBUILD.md`。

```bash
# 在本仓库根目录构建前端
pnpm --dir web install --frozen-lockfile
pnpm --dir web build
# 启动后端服务
go run . start
```

> 💡 **提示**：前端构建产物会被嵌入到 Go 二进制文件中，所以必须先构建前端再启动后端。

离线准备本地构建可使用 `pwsh -NoProfile -File scripts/build-local.ps1`，默认版本为 `v0.1.7-local.<时间戳>`。脚本只写入新的 `build/release-local/` 目录，使用已有缓存；缺少第三方许可证报告时会明确标记。正式材料另按[发布合同](docs/reference/release-ci.md)生成。

本地部署验收建议使用仓库外的独立运行目录，放置程序、配置、数据库及日志；见[本地部署说明](docs/reference/local-deployment.md)。

**开发模式**

```bash
cd web && pnpm install && pnpm run dev
## 新建终端,启动后端服务
go run main.go start
## 访问前端地址
http://localhost:5173
```

### 🔐 默认账户

首次启动后，访问 http://localhost:8080 使用以下默认账户登录管理面板：

- **用户名**：`admin`
- **密码**：`admin`

> ⚠️ **安全提示**：请在首次登录后立即修改默认密码。

### 📝 配置文件

配置文件默认位于 `data/config.json`，首次启动时自动生成。

**完整配置示例：**

```json
{
  "server": {
    "host": "0.0.0.0",
    "port": 8080
  },
  "database": {
    "type": "sqlite",
    "path": "data/data.db"
  },
  "log": {
    "level": "info"
  }
}
```

**配置项说明：**

| 配置项 | 说明 | 默认值 |
|--------|------|--------|
| `server.host` | 监听地址 | `0.0.0.0` |
| `server.port` | 服务端口 | `8080` |
| `database.type` | 数据库类型 | `sqlite` |
| `database.path` | 数据库连接地址 | `data/data.db` |
| `log.level` | 日志级别 | `info` |

**数据库配置：**

程序提供三种数据库驱动；正式支持目标使用 SQLite，MySQL/PostgreSQL 仍为范围外配置：

| 类型 | `database.type` | `database.path` 格式 |
|------|-----------------|---------------------|
| SQLite | `sqlite` | `data/data.db` |
| MySQL | `mysql` | `user:password@tcp(host:port)/dbname` |
| PostgreSQL | `postgres` | `postgresql://user:password@host:port/dbname?sslmode=verify-full` |

**MySQL 配置示例：**

```json
{
  "database": {
    "type": "mysql",
    "path": "root:password@tcp(127.0.0.1:3306)/octopus-roam"
  }
}
```

**PostgreSQL 配置示例：**

```json
{
  "database": {
    "type": "postgres",
    "path": "postgresql://user:password@localhost:5432/octopus-roam?sslmode=verify-full"
  }
}
```

> 💡 **提示**：MySQL 和 PostgreSQL 需要先手动创建数据库，程序会自动创建表结构。

**环境变量：**

所有配置项均可通过环境变量覆盖，格式为 `OCTOPUS_ROAM_` + 配置路径（用 `_` 连接）：

| 环境变量 | 对应配置项 |
|----------|-----------|
| `OCTOPUS_ROAM_SERVER_PORT` | `server.port` |
| `OCTOPUS_ROAM_SERVER_HOST` | `server.host` |
| `OCTOPUS_ROAM_DATABASE_TYPE` | `database.type` |
| `OCTOPUS_ROAM_DATABASE_PATH` | `database.path` |
| `OCTOPUS_ROAM_LOG_LEVEL` | `log.level` |
| `OCTOPUS_ROAM_GITHUB_PAT` | 固定 Octopus Roam 发布 API 的可选速率限制令牌（不会发送给归档主机） |


## 📸 界面预览

### 🖥️ 桌面端

<div align="center">
<table>
<tr>
<td align="center"><b>首页</b></td>
<td align="center"><b>渠道</b></td>
<td align="center"><b>分组</b></td>
</tr>
<tr>
<td><img src="web/public/screenshot/desktop-home.png" alt="首页" width="400"></td>
<td><img src="web/public/screenshot/desktop-channel.png" alt="渠道" width="400"></td>
<td><img src="web/public/screenshot/desktop-group.png" alt="分组" width="400"></td>
</tr>
<tr>
<td align="center"><b>价格</b></td>
<td align="center"><b>日志</b></td>
<td align="center"><b>设置</b></td>
</tr>
<tr>
<td><img src="web/public/screenshot/desktop-price.png" alt="价格" width="400"></td>
<td><img src="web/public/screenshot/desktop-log.png" alt="日志" width="400"></td>
<td><img src="web/public/screenshot/desktop-setting.png" alt="设置" width="400"></td>
</tr>
</table>
</div>

### 📱 移动端

<div align="center">
<table>
<tr>
<td align="center"><b>首页</b></td>
<td align="center"><b>渠道</b></td>
<td align="center"><b>分组</b></td>
<td align="center"><b>价格</b></td>
<td align="center"><b>日志</b></td>
<td align="center"><b>设置</b></td>
</tr>
<tr>
<td><img src="web/public/screenshot/mobile-home.png" alt="移动端首页" width="140"></td>
<td><img src="web/public/screenshot/mobile-channel.png" alt="移动端渠道" width="140"></td>
<td><img src="web/public/screenshot/mobile-group.png" alt="移动端分组" width="140"></td>
<td><img src="web/public/screenshot/mobile-price.png" alt="移动端价格" width="140"></td>
<td><img src="web/public/screenshot/mobile-log.png" alt="移动端日志" width="140"></td>
<td><img src="web/public/screenshot/mobile-setting.png" alt="移动端设置" width="140"></td>
</tr>
</table>
</div>


## 📖 功能说明

### 📡 渠道管理

渠道用于配置供应商地址、上游 Key、可用协议和模型授权。

网关根据 Base URL 和所选供应商的协议路径生成请求地址：

| 协议 | 默认路径 | Base URL 示例 |
| --- | --- | --- |
| OpenAI Chat | `/v1/chat/completions` | `https://api.openai.com` |
| OpenAI Responses | `/v1/responses` | `https://api.openai.com` |
| Anthropic Messages | `/v1/messages` | `https://api.anthropic.com` |
| Gemini | `/v1beta/models/{model}:generateContent` | `https://generativelanguage.googleapis.com` |

渠道表单只读展示生效的协议路径，并支持复制。新建渠道或主动修改地址时，Base URL 末尾与端点开头重复的完整 `/v1` 段会合并，反向代理前缀和其他版本段保留。旧渠道仅修改名称、协议开关或末尾斜杠时，继续使用原有地址规则。

#### Gemini 原生接入

选择 Google Gemini 预设，填写上游 API Key 后获取模型。支持 Gemini Developer API 的普通生成、SSE、函数调用和分页模型发现，可原生透传，也可与 OpenAI Chat、Responses、Anthropic Messages 双向转换。流式生成使用 `streamGenerateContent?alt=sse`，模型发现使用 `/v1beta/models`。已有渠道及恢复的旧备份需要显式选择 Gemini 协议。

当前接入使用 Developer API Key，范围不包含 Vertex AI、Interactions API 和 Other 自定义路径的 Gemini 入口。网关调用方式见 [Gemini 客户端接入](#gemini)。

#### 渠道兼容选项

- **清理 Responses 历史**：仅移除顶层 `previous_response_id` 和 `input` 第一层的 `item_reference` 项，保留其他客户端历史、工具关联、ID 和密文。客户端须提供所需历史，详见[历史清理合同](docs/reference/responses-history-cleanup.md)。
- **自定义 Header 仅获取模型**：将渠道的自定义 Header 限定用于模型获取与刷新。

两个开关均默认关闭，随渠道配置保存。

### 🛡️ 路由与健康保护

可配置固定间隔或指数退避、尝试次数上限和响应超时；手动模式与故障转移模式分别保留各自参数。全局默认策略可应用到已有分组，同时保留各组的模式、成员、顺序和当前选择。

成员健康状态跨请求跟踪，支持冷却与恢复探测。故障转移模式下可手动切换到其他可用成员，或解除成员冷却。流式响应开始前可重试；响应已开始后不重放请求。

日志展示尝试次数、重试与错误计数、下次重试倒计时、渠道健康状态及实际使用的渠道 Key 名称。进行中请求置顶，并可按进行中、成功、失败和已取消筛选。

### 🚦 渠道并发控制

并发上限 `0` 表示不限；正数表示该渠道的全部 Key 和分组共享并发额度与 FIFO 请求队列。流式请求占用额度直到结束，界面可查看活动和等待数量。

使用相同专用代理配置的渠道复用连接。成功交付流式终态后，收尾读取有时间和大小限制，避免上游迟迟不结束导致并发额度持续占用。

### 🔃 自动模型维护

定时渠道更新默认关闭，默认周期为 1440 分钟；自动追加匹配分组成员也默认关闭。渠道默认跟随全局更新，可单独退出；退出后不参与定时更新和批量刷新。

全部启用 Key 刷新成功后才提交模型变更。成功空结果会清理失效模型和成员，保留渠道与分组实体。分组默认使用关键词匹配，也可选择严格匹配以排除后缀变体；自动追加只补齐匹配的已有分组。

渠道页和分组页共享同一个批量刷新任务及进度，覆盖已启用且跟随全局更新的渠道，不受搜索和分类筛选影响。切页后任务继续，重复点击不重入；每个渠道探测前再次核对资格。浏览器重载不会恢复任务，仍可显式刷新单个渠道。

### 🎛️ 可视化模型过滤

全局与渠道过滤共用可视化编辑器，支持保留/排除、等于/开头/结尾/包含匹配，以及 AND/OR 条件组合，也可直接编辑正则表达式。

手写表达式无法还原成条件时，切换到可视化编辑只清空草稿，取消会保留原值；渠道过滤随渠道保存提交。当前预览展示表达式，暂不提供实际模型列表预览和样例测试。

### ⏱️ 冷却规则与 Webhook 通知

渠道可按需添加冷却规则，以 HTTP 状态、上游错误 code/type 或忽略英文字母大小写的普通文本关键词匹配。两项同时填写时使用 AND；每条规则指定冷却时间和范围。默认规则为空，沿用原有重试行为。

| 范围 | 影响的请求 |
| --- | --- |
| 模型级 | 该渠道的实际上游模型，跨 Key 和分组共享 |
| Key 级 | 同一渠道中使用该 Key 的全部模型 |
| 渠道级 | 该渠道的全部模型和 Key |

只有真实 Relay 上游失败触发规则，包括 HTTP 200 中的流式错误；模型探测和客户端取消不会触发。多个冷却来源取较晚截止时间，成功请求和模型刷新不解除冷却。等待时释放渠道并发额度；解除成员冷却不会清除共享规则冷却。规则配置持久化并随备份保存，活动倒计时重启清空。

Webhook 支持配置故障阈值、通知目标和模板，并可发送测试通知。事件包括分组故障、恢复，以及按规则开启的冷却通知。规则通知默认关闭，每轮新冷却触发一次，活动期间延长截止时间不重复通知。默认模板支持冷却事件；旧自定义模板需补充有效的 `cooldown` 分支。

### 🔐 备份、恢复与升级

备份使用至少 12 个字符的独立口令，下载为加密 JSON。口令无法找回，应单独保管。导出包含渠道、Key、分组、分类、冷却规则等持久化数据。完整恢复使用空实例；增量导入检查引用关系，配置或凭据冲突时整次拒绝。

当前 v0.1.7 源码接受本产品内容版本 1000～1008，以及已审计的无标识上游格式 0/5；导出按实际使用的功能选择所需内容版本。Gemini 配置可与两种小时统计归档共存，完整矩阵见[备份完整性与兼容说明](docs/reference/backup-integrity.md)。

**v0.1.6 及更早程序不能恢复新渠道地址处理和 Gemini 使用的 1007/1008 内容版本。** 升级前保留旧程序、配置和完整数据库快照；回退使用该快照，会丢失其后的新增数据，手改备份版本号不能使其兼容。遗留小时统计保留与旧备份离线转换见[小时统计恢复](docs/reference/hourly-statistics-recovery.md)。

设置页只检查 Octopus Roam 自己的发布源。稳定版升级到更高稳定版，官方 RC 可升级到更高 RC 或对应稳定版；更新包须通过同一版本的 `SHA256SUMS` 校验。Windows 使用原生更新助手，容器通过替换镜像升级。安装、Windows 首次迁移及恢复步骤见[本地部署](docs/reference/local-deployment.md)和[升级说明](docs/reference/upgrade-r1.md)。

---

### 📁 分组管理

分组用于将多个渠道聚合为一个统一的对外模型名称。

当前源码支持一层自定义平台分类，可创建、改名、删除，并手动将分组放入指定分类或“未分类”；删除分类只解除归属。分类与归属保存于服务端，分类筛选和折叠属于浏览器偏好。名称搜索、排序、筛选后计数、空分类管理及虚拟化保持可用。分类变化不改变路由、成员顺序、手动选择、失败计数或冷却状态。

**核心概念：**

- **分组名称** 即程序对外暴露的模型名称
- 调用 API 时，将请求中的 `model` 参数设置为分组名称即可

> 💡 **示例**：创建分组名称为 `gpt-4o`，将多个供应商的 GPT-4o 渠道加入该分组，即可通过统一的 `model: gpt-4o` 访问所有渠道。

---

### 💰 价格管理

管理系统中的模型价格信息。

**数据来源：**

- 系统会定期从 [models.dev](https://github.com/sst/models.dev) 同步更新模型价格数据
- 当创建渠道时，若渠道包含的模型不在 models.dev 中，系统会自动在此页面创建该模型的价格信息,所以此页面显示的是没有从上游获取到价格的模型，用户可以手动设置价格
- 也支持手动创建 models.dev 中已存在的模型，用于自定义价格

**价格优先级：**

| 优先级 | 来源 | 说明 |
|:------:|------|------|
| 🥇 高 | 本页面 | 用户在价格管理页面设置的价格 |
| 🥈 低 | models.dev | 自动同步的默认价格 |

> 💡 **提示**：如需覆盖某个模型的默认价格，只需在价格管理页面为其设置自定义价格即可。

---

### ⚙️ 设置

系统全局配置项。

**统计保存周期（分钟）：**

由于程序涉及大量统计项目，若每次请求都直接写入数据库会影响读写性能。因此程序采用以下策略：

- 统计数据先保存在 **内存** 中
- 按设定的周期 **定期批量写入** 数据库

> ⚠️ **重要提示**：退出程序时，请使用正常的关闭方式（如 `Ctrl+C` 或发送 `SIGTERM` 信号），以确保内存中的统计数据能正确写入数据库。**请勿使用 `kill -9` 等强制终止方式**，否则可能导致统计数据丢失。




## 🔌 客户端接入

### OpenAI SDK

```python
from openai import OpenAI
import os

client = OpenAI(
    base_url="http://127.0.0.1:8080/v1",
    api_key="sk-octopus-roam-P48ROljwJmWBYVARjwQM8Nkiezlg7WOrXXOWDYY8TI5p9Mzg",
)
completion = client.chat.completions.create(
    model="octopus-roam-openai",  # 填写正确的分组名称
    messages = [
        {"role": "user", "content": "Hello"},
    ],
)
print(completion.choices[0].message.content)
```

### Gemini

使用网关 API 根地址 `http://127.0.0.1:8080/v1beta`，在 `x-goog-api-key` 请求头中填写网关签发的 API Key。将 `{group}` 替换为已配置的分组名称：

| 操作 | 方法与路径 |
| --- | --- |
| 列出可用分组 | `GET /v1beta/models` |
| 普通生成 | `POST /v1beta/models/{group}:generateContent` |
| 流式生成 | `POST /v1beta/models/{group}:streamGenerateContent?alt=sse` |

请求体使用 Gemini 的 `contents`、`parts` 格式，支持函数调用及结果回传。网关按分组路由选择 Gemini 上游或转换为其他受支持协议。此入口需要 v0.1.7 当前源码。

### Claude Code

编辑 `~/.claude/settings.json`

```json
{
  "env": {
    "ANTHROPIC_BASE_URL": "http://127.0.0.1:8080",
    "ANTHROPIC_AUTH_TOKEN": "sk-octopus-roam-",
    "API_TIMEOUT_MS": "3000000",
    "CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC": "1",
    "ANTHROPIC_MODEL": "octopus-roam-sonnet-4-5",
    "ANTHROPIC_SMALL_FAST_MODEL": "octopus-roam-haiku-4-5",
    "ANTHROPIC_DEFAULT_SONNET_MODEL": "octopus-roam-sonnet-4-5",
    "ANTHROPIC_DEFAULT_OPUS_MODEL": "octopus-roam-sonnet-4-5",
    "ANTHROPIC_DEFAULT_HAIKU_MODEL": "octopus-roam-haiku-4-5"
  }
}
```

### Codex

可选的 [Codex 模型目录](docs/reference/codex-catalog.md) 按客户端版本提供 GitHub 发布快照，并应用网关权限过滤。服务端默认开启；在 Codex provider 中配置 `model_catalog_url` 即可使用，也可通过 `codex_catalog.enabled` 关闭。

编辑 `~/.codex/config.toml`

```toml
model = "gpt-5.6-sol"
model_reasoning_effort = "xhigh"
model_provider = "octopus-roam"
preferred_auth_method = "apikey"

[model_providers.octopus-roam]
base_url = "http://127.0.0.1:8080/v1"
# 可选：取消下一行注释，让 Codex 使用网关目录。
# model_catalog_url = "http://127.0.0.1:8080/codex/models"
name = "octopus-roam"
supports_websockets = false
requires_openai_auth = true
wire_api = "responses"
experimental_bearer_token = "sk-octopus-roam-"
```
编辑 `~/.codex/auth.json`

```json
{
  "OPENAI_API_KEY": ""
}
```


---

## 📝 更新日志

[查看详细更新日志](CHANGELOG.md)

## 🤝 致谢

- 🙏 [looplj/axonhub](https://github.com/looplj/axonhub) - 本项目的 LLM API 适配模块直接源自该仓库的实现
- 📊 [sst/models.dev](https://github.com/sst/models.dev) - AI 模型数据库，提供模型价格数据
- 💬 [Linux.do](https://linux.do/)
