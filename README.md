<div align="center">

<img src="web/public/logo.svg" alt="Octopus Roam Logo" width="120" height="120">

### Octopus Roam

**A Simple, Beautiful, and Elegant LLM API Aggregation Service for Individuals**

 English | [简体中文](README_zh.md)

</div>

Octopus Roam is a fork of [bestruirui/octopus](https://github.com/bestruirui/octopus) v0.13.6.

The features and usage below describe the current source for **v0.1.7**, which is in preparation. The latest stable release is **v0.1.6**. The v0.1.7 installation examples below become usable only after its Release and matching artifacts are public; verify their hashes first.

## ✨ Features

### Added and Enhanced Features

- 🔄 **Native Gemini Protocol** — Support content generation, streaming, function calls and model discovery, with bidirectional conversion to OpenAI Chat, Responses and Anthropic Messages.
- 🛡️ **Routing and Health Protection** — Configure fixed intervals or exponential backoff, track member health across requests, and use recovery probes and manual switching in failover mode.
- ⏱️ **Model, Key and Channel Cooldowns** — Set cooldown rules based on upstream error codes or keywords, targeting a model, an individual key or an entire channel.
- 🚦 **Channel Concurrency Control** — Limit concurrent requests per channel with a queue shared across keys and groups.
- 🔃 **Automated Model Maintenance** — Enable scheduled refreshes, share bulk refresh progress across pages, and synchronize group members.
- 🎛️ **Visual Model Filtering** — Combine include/exclude conditions with AND/OR, or edit regular expressions directly.
- 🧩 **Codex Model Catalog** — Serve official model metadata for the client's version, filtered by gateway groups and API key permissions.
- 🔔 **Webhook Notifications** — Receive failure, recovery and rule cooldown notifications with customizable templates.
- 📁 **Platform Categories** — Organize model groups into persistent categories with filtering and collapsible sections.
- 🔐 **Encrypted Backups** — Export and restore configuration data with a separate passphrase, with reference and configuration conflict checks during import.
- 🪟 **Native Windows Management** — Start and stop the service from a menu, enable startup at login, and use a native update helper.

### Retained Upstream Features

- 🔀 **Multi-Channel Aggregation** - Connect multiple LLM provider channels with unified management
- 🔄 **Protocol Conversion** - Seamless conversion between OpenAI Chat / OpenAI Responses / Anthropic API formats
- 💰 **Price Sync** - Automatic model pricing updates
- 🔃 **Model Sync** - Automatic synchronization of available model lists with channels
- 🛡️ **Automatic Failover** - Automatically switches to an available channel when an upstream channel fails
- 🔍 **Real-Time End-to-End Request Visualization** - Watch the complete request path in the frontend from the moment the client sends it
- 📊 **Analytics** - Comprehensive request statistics, token consumption, and cost tracking
- 🎨 **Elegant UI** - Clean and beautiful web management panel
- 📦 **Lightweight Single-Binary Deployment** - Run as a single binary with no external runtime dependencies
- 🗄️ **Database Drivers** - SQLite, MySQL and PostgreSQL; official support targets use SQLite

## Support scope

Official support targets are the native Windows amd64 application with SQLite, and the Linux amd64 image with SQLite on a Linux amd64 host running Docker Engine, including Compose. WSL2 / WSL Containers is expected to be compatible.

Native Linux, macOS and Android builds and other image architectures are experimental. MySQL/PostgreSQL functionality and tests remain available outside the official support scope. See the [support matrix and acceptance status](docs/reference/support.md) and the [documentation index](docs/README.md) for deployment, backup and upgrade guides.

## 🚀 Quick Start

These examples target **v0.1.7**. Before installing, confirm that this exact Release is public and verify its ZIP checksums or image digest against the release manifests. These instructions do not report publication or completed artifact acceptance. When upgrading from v0.1.0, follow the [current upgrade guide](docs/reference/upgrade-r1.md). The first Windows migration from the old layout requires manually updating both the executable and cmd entry.

### 🐳 Linux amd64 / Docker Engine

On a Linux amd64 host with Docker Engine installed, create a dedicated data directory on a Linux filesystem and start a new instance with the v0.1.7 image:

```bash
mkdir ./octopus-roam-data
docker run --detach --name octopus-roam \
  --publish 127.0.0.1:8080:8080 \
  --volume "$(pwd)/octopus-roam-data:/app/data" \
  --env PUID="$(id -u)" --env PGID="$(id -g)" \
  ghcr.io/ink-lotus/octopus-roam:v0.1.7-amd64
```

Data persists in the host directory. The example maps the application user to your Linux UID/GID and listens on the host's loopback address at `http://127.0.0.1:8080`; use SSH port forwarding to access a remote host. Change the default password after first login. For an existing deployment, follow the [upgrade and recovery steps](docs/reference/upgrade-r1.md) and retain its data and permission settings.

### Docker Compose

In the repository's `docker-compose.yml`, replace `/path/to/data` with the absolute path to a dedicated Linux data directory. For local access only, set the port mapping to `127.0.0.1:8080:8080`. Set `PUID` and `PGID` in the service's `environment` when a specific application UID/GID is needed; the current image defaults both to `0` when omitted.

For a new instance, choose either Docker run or Compose. The Compose file requires an explicit published tag; from its directory in a Linux shell, run:

```bash
export OCTOPUS_ROAM_VERSION='v0.1.7-amd64'
docker compose config --quiet
docker compose up -d
```

The stable release updates `latest`; RC releases do not. Use an exact published tag or a verified digest and follow the [upgrade and backup instructions](docs/reference/upgrade-r1.md) when replacing an existing container. WSL2 / WSL Containers remains an expected-compatible option; host mounts, permissions and networking may differ from Linux and are not separately required release tests.


### 📦 Download from Release

Download the [Windows amd64 ZIP](https://github.com/Ink-lotus/octopus-roam/releases/download/v0.1.7/octopus-roam-windows-amd64.zip), or an experimental ZIP for another platform, and [SHA256SUMS](https://github.com/Ink-lotus/octopus-roam/releases/download/v0.1.7/SHA256SUMS) from [v0.1.7](https://github.com/Ink-lotus/octopus-roam/releases/tag/v0.1.7), verify the checksum, and extract the entire archive into a permanent folder. The same release includes [corresponding source](https://github.com/Ink-lotus/octopus-roam/releases/download/v0.1.7/octopus-roam-source-v0.1.7.zip), original notices and rebuild instructions.

**Windows:** double-click `octopus-roam.cmd` and choose a numbered option:

1. Start the service.
2. Start the service and enable automatic startup.
3. Stop the service.
4. Stop the service and disable automatic startup.

The first start creates the configuration and data directories automatically. The default management address is `http://127.0.0.1:8080`; existing configuration is preserved. Closing the menu leaves the service running; choose `3` or `4` to stop it. v0.1.7 uses one cmd entry and native executable commands, with a per-user scheduled logon task. Published v0.1.0 packages still require their `windows` support folder. The first migration to the native layout requires manually updating both the executable and cmd entry; see the [migration instructions](docs/reference/local-deployment.md#从旧脚本布局迁移).

**Experimental native Linux / macOS and other builds:** run in the extracted directory; native process upgrade and recovery remain unvalidated:

```bash
./octopus-roam start
```

### 🛠️ Build from Source

**Requirements:**
- Go 1.27.3
- Node.js 24.18.0
- pnpm 11.15.1

These are the reviewed release tool versions. See the release's `REBUILD.md` for source verification and offline reproduction.

```bash
# From this repository's root, build the frontend
pnpm --dir web install --frozen-lockfile
pnpm --dir web build
# Start the backend service
go run . start
```

> 💡 **Tip**: The frontend build artifacts are embedded into the Go binary, so you must build the frontend before starting the backend.

For an offline local build, use `pwsh -NoProfile -File scripts/build-local.ps1`. The default version is `v0.1.7-local.<timestamp>`. The helper writes only to a new `build/release-local/` directory, uses existing caches, and reports when the third-party license report is unavailable. Reviewed release materials use the separate [release contract](docs/reference/release-ci.md).

For local deployment validation, keep the executable, configuration, database, and logs in a separate directory outside the repository. See the [local deployment guide (Chinese)](docs/reference/local-deployment.md).

**Development Mode**

```bash
cd web && pnpm install && pnpm run dev
## Open a new terminal, start the backend service
go run main.go start
## Access the frontend at
http://localhost:5173
```

### 🔐 Default Credentials

After first launch, visit http://localhost:8080 and log in to the management panel with:

- **Username**: `admin`
- **Password**: `admin`

> ⚠️ **Security Notice**: Please change the default password immediately after first login.

### 📝 Configuration File

The configuration file is located at `data/config.json` by default and is automatically generated on first startup.

**Complete Configuration Example:**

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

**Configuration Options:**

| Option | Description | Default |
|--------|-------------|---------|
| `server.host` | Listen address | `0.0.0.0` |
| `server.port` | Server port | `8080` |
| `database.type` | Database type | `sqlite` |
| `database.path` | Database connection string | `data/data.db` |
| `log.level` | Log level | `info` |

**Database Configuration:**

Three database drivers are available. Official support targets use SQLite; MySQL/PostgreSQL configurations remain outside that scope:

| Type | `database.type` | `database.path` Format |
|------|-----------------|-----------------------|
| SQLite | `sqlite` | `data/data.db` |
| MySQL | `mysql` | `user:password@tcp(host:port)/dbname` |
| PostgreSQL | `postgres` | `postgresql://user:password@host:port/dbname?sslmode=verify-full` |

**MySQL Configuration Example:**

```json
{
  "database": {
    "type": "mysql",
    "path": "root:password@tcp(127.0.0.1:3306)/octopus-roam"
  }
}
```

**PostgreSQL Configuration Example:**

```json
{
  "database": {
    "type": "postgres",
    "path": "postgresql://user:password@localhost:5432/octopus-roam?sslmode=verify-full"
  }
}
```

> 💡 **Tip**: MySQL and PostgreSQL require manual database creation. The application will automatically create the table structure.

### 🌐 Environment Variables

All configuration options can be overridden via environment variables using the format `OCTOPUS_ROAM_` + configuration path (joined with `_`):

| Environment Variable | Configuration Option |
|---------------------|---------------------|
| `OCTOPUS_ROAM_SERVER_PORT` | `server.port` |
| `OCTOPUS_ROAM_SERVER_HOST` | `server.host` |
| `OCTOPUS_ROAM_DATABASE_TYPE` | `database.type` |
| `OCTOPUS_ROAM_DATABASE_PATH` | `database.path` |
| `OCTOPUS_ROAM_LOG_LEVEL` | `log.level` |
| `OCTOPUS_ROAM_GITHUB_PAT` | Optional token for the fixed Octopus Roam release API (never sent to asset hosts) |

## 📸 Screenshots

### 🖥️ Desktop

<div align="center">
<table>
<tr>
<td align="center"><b>Dashboard</b></td>
<td align="center"><b>Channel Management</b></td>
<td align="center"><b>Group Management</b></td>
</tr>
<tr>
<td><img src="web/public/screenshot/desktop-home.png" alt="Dashboard" width="400"></td>
<td><img src="web/public/screenshot/desktop-channel.png" alt="Channel" width="400"></td>
<td><img src="web/public/screenshot/desktop-group.png" alt="Group" width="400"></td>
</tr>
<tr>
<td align="center"><b>Price Management</b></td>
<td align="center"><b>Logs</b></td>
<td align="center"><b>Settings</b></td>
</tr>
<tr>
<td><img src="web/public/screenshot/desktop-price.png" alt="Price Management" width="400"></td>
<td><img src="web/public/screenshot/desktop-log.png" alt="Logs" width="400"></td>
<td><img src="web/public/screenshot/desktop-setting.png" alt="Settings" width="400"></td>
</tr>
</table>
</div>

### 📱 Mobile

<div align="center">
<table>
<tr>
<td align="center"><b>Home</b></td>
<td align="center"><b>Channel</b></td>
<td align="center"><b>Group</b></td>
<td align="center"><b>Price</b></td>
<td align="center"><b>Logs</b></td>
<td align="center"><b>Settings</b></td>
</tr>
<tr>
<td><img src="web/public/screenshot/mobile-home.png" alt="Mobile Home" width="140"></td>
<td><img src="web/public/screenshot/mobile-channel.png" alt="Mobile Channel" width="140"></td>
<td><img src="web/public/screenshot/mobile-group.png" alt="Mobile Group" width="140"></td>
<td><img src="web/public/screenshot/mobile-price.png" alt="Mobile Price" width="140"></td>
<td><img src="web/public/screenshot/mobile-log.png" alt="Mobile Logs" width="140"></td>
<td><img src="web/public/screenshot/mobile-setting.png" alt="Mobile Settings" width="140"></td>
</tr>
</table>
</div>


## 📖 Documentation

### 📡 Channel Management

Channels hold a provider's address, upstream keys, protocol choices and model grants.

The gateway builds request URLs from the Base URL and the selected provider's protocol paths:

| Protocol | Default Path | Example Base URL |
| --- | --- | --- |
| OpenAI Chat | `/v1/chat/completions` | `https://api.openai.com` |
| OpenAI Responses | `/v1/responses` | `https://api.openai.com` |
| Anthropic Messages | `/v1/messages` | `https://api.anthropic.com` |
| Gemini | `/v1beta/models/{model}:generateContent` | `https://generativelanguage.googleapis.com` |

Effective protocol paths are shown as read-only, copyable values in the channel form. When creating a channel or changing its address, a trailing `/v1` in the Base URL is combined with an endpoint's leading `/v1`. Reverse-proxy prefixes and other version segments are preserved. Existing channels retain their address behavior when only the name, protocol switches or trailing slash changes.

#### Native Gemini

Choose the Google Gemini preset, enter the upstream API key and fetch its models. Gemini Developer API supports ordinary generation, SSE, function calls and paginated model discovery, with native passthrough and bidirectional conversion to OpenAI Chat, Responses and Anthropic Messages. Streaming uses `streamGenerateContent?alt=sse`; model discovery uses `/v1beta/models`. Existing channels and restored legacy backups require an explicit Gemini protocol selection.

The current integration uses Developer API keys. Vertex AI, Interactions API and an Other/custom-path Gemini entry are outside its scope. See [Gemini client integration](#gemini) for the gateway endpoints.

#### Channel Compatibility Options

- **Responses history cleanup** removes only the top-level `previous_response_id` and first-level `input` entries of type `item_reference`. It preserves other client-provided history, tool associations, IDs and encrypted content. The client must supply the required history; see the [history contract](docs/reference/responses-history-cleanup.md).
- **Custom headers for model discovery only** limits the channel's custom headers to model discovery and refresh.

Both options default to off and are saved with the channel.

### 🛡️ Routing and Health Protection

Configure fixed intervals or exponential backoff, attempt limits and response timeouts. Manual and failover modes retain their own settings. Global routing defaults can also be applied to existing groups while preserving their mode, members, order and current selection.

Member health is tracked across requests, with cooldowns and recovery probes. In failover mode, you can manually select another available member or release a member cooldown. Streaming requests can retry before the response starts; once it has started, they are not replayed.

Logs show attempts, retries, errors, the next retry countdown, channel health and the selected channel key's name. Active requests stay at the top, and filters separate running, successful, failed and canceled requests.

### 🚦 Channel Concurrency Control

A channel limit of `0` is unlimited. A positive limit shares capacity and a FIFO queue across all keys and groups using that channel. Streaming requests occupy capacity until they finish; the UI shows active and waiting requests.

Channels with the same dedicated proxy configuration reuse connections. Stream cleanup after a successful terminal event is bounded so that a slow upstream tail cannot hold capacity indefinitely.

### 🔃 Automated Model Maintenance

Scheduled channel updates default to off, with a default interval of 1440 minutes. Automatic additions to matching groups are also off by default. Channels follow global updates unless opted out; opting out excludes them from scheduled updates and bulk refresh.

Model changes commit only after all enabled keys refresh successfully. A successful empty result clears obsolete models and members while preserving channel and group entities. Keyword matching is the default; exact matching excludes suffix variants. Automatic additions populate matching existing groups.

The channel and group pages share one bulk refresh task and progress display. It covers enabled channels that follow global updates, regardless of search or category filters. Switching pages keeps it running, and repeated clicks do not start another task. Eligibility is checked again before each channel is probed; reloading the browser does not resume the task. Explicit single-channel refresh remains available.

### 🎛️ Visual Model Filtering

Global and channel filters share a visual editor with include/exclude conditions, exact/prefix/suffix/contains matching and AND/OR combinations. You can also edit regular expressions directly.

If a handwritten expression cannot be converted into conditions, switching to visual editing clears only the draft; canceling preserves the saved value. Channel changes are committed when the channel is saved. The preview shows the expression; actual-model previews and sample tests are not currently included.

### ⏱️ Cooldown Rules and Webhook Notifications

Optional channel rules match an exact HTTP status or upstream error code/type, a case-insensitive text keyword, or both using AND. Each rule sets a duration and scope; an empty rule list retains the existing retry behavior.

| Scope | Affected Requests |
| --- | --- |
| Model | The actual upstream model on that channel, across keys and groups |
| Key | All models using that key on the same channel |
| Channel | All models and keys on that channel |

Only actual upstream Relay failures trigger rules, including errors inside an HTTP 200 stream. Model discovery and client cancellation do not trigger them. Overlapping cooldowns use the latest deadline; successful requests and model refreshes do not clear them. Waiting releases channel capacity. Releasing a member cooldown does not clear a shared rule cooldown. Rule configuration persists and is backed up; active timers reset on restart.

Webhook targets support configurable failure thresholds, templates and test delivery. Notifications cover group failure and recovery, plus optional rule cooldown events. Rule notifications default to off and fire once per new cooldown period; extending an active cooldown does not send another notification. The default template supports cooldown events; older custom templates need a valid `cooldown` branch.

### 🔐 Backups, Recovery and Upgrades

Backups use a separate passphrase of at least 12 characters and download as encrypted JSON. Keep the passphrase separately: it cannot be recovered. Exports include channels, keys, groups, categories, cooldown rules and other persistent data. Complete restoration uses an empty instance; incremental imports check references and reject conflicting configurations or credentials as a whole.

The current v0.1.7 source accepts this product's content versions 1000–1008 and audited unmarked upstream formats 0/5. Exports select the required content version from the features in use. Gemini configurations can coexist with both hourly archive formats. See the [backup integrity and compatibility rules](docs/reference/backup-integrity.md) for the full matrix.

**v0.1.6 and earlier cannot restore content versions 1007/1008**, used by the new channel path handling and Gemini support. Before upgrading, retain the old program, configuration and a complete database snapshot. Rollback uses that snapshot and loses data added afterward; editing a backup version number does not make it compatible. Legacy hourly statistics and offline backup conversion are covered in [hourly recovery](docs/reference/hourly-statistics-recovery.md).

The Settings page checks Octopus Roam's own release source. Stable builds update to higher stable versions; official RCs can update to a higher RC or the corresponding stable version. Update archives are checked against the same release's `SHA256SUMS`. Windows uses the native update helper; containers are upgraded by replacing the image. See [local deployment](docs/reference/local-deployment.md) and the [upgrade guide](docs/reference/upgrade-r1.md) for installation, the first Windows migration and recovery steps.

---

### 📁 Group Management

Groups aggregate multiple channels into a unified external model name.

Current source supports one level of custom platform categories. Create, rename or delete categories, then assign each group manually to a category or Uncategorized. Deleting a category only removes assignments. Categories and assignments are stored on the server; category filters and collapsed sections are browser preferences. Name search, sorting, filtered counts, empty categories and virtualization remain available. Category changes preserve routing, member order, manual selection, failure counts and cooldowns.

**Core Concepts:**

- **Group name** is the model name exposed by the program
- When calling the API, set the `model` parameter to the group name

> 💡 **Example**: Create a group named `gpt-4o`, add multiple providers' GPT-4o channels to it, then access all channels via a unified `model: gpt-4o`.

---

### 💰 Price Management

Manage model pricing information in the system.

**Data Sources:**

- The system periodically syncs model pricing data from [models.dev](https://github.com/sst/models.dev)
- When creating a channel, if the channel contains models not in models.dev, the system automatically creates pricing information for those models on this page, so this page displays models that haven't had their prices fetched from upstream, allowing users to set prices manually
- Manual creation of models that exist in models.dev is also supported for custom pricing

**Price Priority:**

| Priority | Source | Description |
|:--------:|--------|-------------|
| 🥇 High | This Page | Prices set by user in price management page |
| 🥈 Low | models.dev | Auto-synced default prices |

> 💡 **Tip**: To override a model's default price, simply set a custom price for it in the price management page.

---

### ⚙️ Settings

Global system configuration.

**Statistics Save Interval (minutes):**

Since the program handles numerous statistics, writing to the database on every request would impact read/write performance. The program uses this strategy:

- Statistics are first stored in **memory**
- Periodically **batch-written** to the database at the configured interval

> ⚠️ **Important**: When exiting the program, use proper shutdown methods (like `Ctrl+C` or sending `SIGTERM` signal) to ensure in-memory statistics are correctly written to the database. **Do NOT use `kill -9` or other forced termination methods**, as this may result in statistics data loss.

---

## 🔌 Client Integration

### OpenAI SDK

```python
from openai import OpenAI
import os

client = OpenAI(
    base_url="http://127.0.0.1:8080/v1",
    api_key="sk-octopus-roam-P48ROljwJmWBYVARjwQM8Nkiezlg7WOrXXOWDYY8TI5p9Mzg",
)
completion = client.chat.completions.create(
    model="octopus-roam-openai",  # Use the correct group name
    messages = [
        {"role": "user", "content": "Hello"},
    ],
)
print(completion.choices[0].message.content)
```

### Gemini

Use the gateway API root `http://127.0.0.1:8080/v1beta` and put your gateway API key in the `x-goog-api-key` header. Replace `{group}` with a configured group name:

| Operation | Method and Path |
| --- | --- |
| List available groups | `GET /v1beta/models` |
| Generate content | `POST /v1beta/models/{group}:generateContent` |
| Stream content | `POST /v1beta/models/{group}:streamGenerateContent?alt=sse` |

Requests use Gemini `contents` and `parts`, including function calls and their results. Group routing selects a native Gemini upstream or converts to another supported protocol. This entry requires the current source for v0.1.7.

### Claude Code

Edit `~/.claude/settings.json`

```json
{
  "env": {
    "ANTHROPIC_BASE_URL": "http://127.0.0.1:8080",
    "ANTHROPIC_AUTH_TOKEN": "sk-octopus-roam-P48ROljwJmWBYVARjwQM8Nkiezlg7WOrXXOWDYY8TI5p9Mzg",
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

The [Codex model catalog](docs/reference/codex-catalog.md) serves the matching GitHub release snapshot with gateway permissions and is enabled by default. Set `model_catalog_url` in the Codex provider configuration to use it; `codex_catalog.enabled` can disable it on the gateway.

Edit `~/.codex/config.toml`

```toml
model = "gpt-5.6-sol"
model_reasoning_effort = "xhigh"
model_provider = "octopus-roam"
preferred_auth_method = "apikey"

[model_providers.octopus-roam]
base_url = "http://127.0.0.1:8080/v1"
# Optional: uncomment to let Codex use the gateway catalog.
# model_catalog_url = "http://127.0.0.1:8080/codex/models"
name = "octopus-roam"
supports_websockets = false
requires_openai_auth = true
wire_api = "responses"
experimental_bearer_token = "sk-octopus-roam-"
```

Edit `~/.codex/auth.json`

```json
{
  "OPENAI_API_KEY": ""
}
```

---

## 📝 Changelog

[Read the detailed changelog](CHANGELOG.md)

## 🤝 Acknowledgments

- 🙏 [looplj/axonhub](https://github.com/looplj/axonhub) - The LLM API adaptation module in this project is directly derived from this repository
- 📊 [sst/models.dev](https://github.com/sst/models.dev) - AI model database providing model pricing data
- 💬 [Linux.do](https://linux.do/)
