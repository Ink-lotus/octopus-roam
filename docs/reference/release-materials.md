# 材料生产与验收目录入口

当前脚本只接受 `v0.1.7` / `v0.1.7-rc.N`（N 为无前导零的正整数）、main 历史中的完整小写 40 位 commit SHA 和该 commit 的 Unix 时间戳。本轮准备 v0.1.7，候选显式使用 `publish=false`；正式发布另行授权，v0.1.6 及更早公开产物保持原样。材料生产仍须先完成回归并冻结准确源码，再审查真实来源、许可证、Go 1.27.3 复建和 LGPL 再链接，生产全部 11 个程序 ZIP 及四架构镜像。所有完成结论以本轮准确输入和实际结果为准。

后续版本按[当前支持矩阵](support.md)和[发布门禁](release-ci.md)准备材料：Windows amd64 原生 / SQLite，以及 Linux amd64 宿主上的 Docker Engine / amd64 镜像 / SQLite，包含文档提供的 Compose 入口。Linux 首次开发产物应用验收已由 C02 的 `9a7ed524bf763bc776ef291a0998aeb715700ad4` 完成，v0.1.7 新候选仍独立验收；WSL2 / WSL Containers 为预期兼容，不再设置独立发布必验项。其余目标保持原有实验性或范围外状态，产物合同仍要求全部 11 ZIP、四架构镜像、对应源码、编译版本和完整哈希。

当前 Release Notes 路径固定为该 commit 的 `docs/releases/v0.1.7.md` Git blob。`main.go` 的版本注释、`web/package.json` 的无 `v` 版本、说明首行和所有命令的版本必须一致。脚本保留说明原字节（包括换行和尾部空行），不读工作区替代文件或旧 `plan/` 路径。说明的 `release_notes_path` / `release_notes_sha256` 贯通材料、生产记录、build、artifact 及派生验收目录；RC 转正式版需要新准确 commit、重新审核和重新生成对应输入，不能只重命名附件。

### 支持范围与交付文案

v0.1.7 的说明与材料使用一致的支持范围，并区分开发验收、候选和正式发布 run 的结果：

- `INSTALL.md`：写明 Windows 原生与 Linux amd64 Docker / Compose 安装入口、Linux 专用数据目录和运行用户权限、正常停止、旧版升级及备份恢复；WSL2 / WSL Containers 仅标为预期兼容。按支持矩阵引用 C02 首次开发验收和本轮候选的各自准确产物，不混用结论。
- 源码 ZIP 顶层 README 和 `application/` 下的双语 README：写明相同平台与数据库范围、实验性目标和完整交付矩阵。安装说明与源码包顶层 README 须自含支持范围，不能只给仓库文档链接。
- 新版 Release Notes 与 CHANGELOG：记录 Gemini、渠道地址、代理连接与流式收尾、Logo 和维护变化，以及 1007/1008 的恢复与降级限制。格式 1/2 归档及冷却规则按实际内容选择最高所需版本；真实 v0.1.6 不能恢复 1007/1008。准备文案不声称本版已经公开或实际产物验收完成。本轮变化见 [CHANGELOG 的 v0.1.7 条目](../../CHANGELOG.md)；已发布v0.1.6及更早说明保持原样。

当前统一状态为：Windows amd64 原生 + SQLite 和 Linux amd64 Docker / Compose + SQLite 正式支持，C02 的首次开发产物应用验收已完成；v0.1.7 候选必须使用本轮新 ZIP/镜像完成验收。WSL2 / WSL Containers 预期兼容，不再单列发布必验项。C02 准确输入、产物摘要与范围见[支持矩阵](support.md)。MySQL/PostgreSQL 仍为正式支持范围外；本版保留既有迁移与格式2归档，并支持与1006～1008共存，不扩大正式支持范围。

`INSTALL.md` 来自审核输入中的独立文档，源码包顶层 README 来自 `source-template.zip`；仓库没有独立的自动文案模板。生产器不会根据本页自动改写它们。准备下一批材料时更新这两处输入及模板内的相应副本，核对同一批内容与哈希；已经封存或公开的说明、源码包和其他附件保留原样。

## 1. 准备审核后的输入

在独立目录准备 `inputs.json`、应用源码模板 ZIP、CSV、五份说明、四份 Alpine ZIP 和 `tool-inputs.json`。输入清单每个路径相对于清单所在目录，必须指向目录内的常规文件；每个文件都填写实际 SHA-256。完整输入清单本身也需审核哈希。

```json
{
  "schema": 1,
  "version": "v0.1.7",
  "commit": "<完整候选SHA>",
  "source": {"path": "source-template.zip", "sha256": "<实际SHA256>"},
  "license_report": {"path": "THIRD_PARTY_LICENSES.csv", "sha256": "<实际SHA256>"},
  "tool_inputs": {"path": "tool-inputs.json", "sha256": "<实际SHA256>"},
  "documents": {
    "THIRD-PARTY-NOTICES.md": {"path": "THIRD-PARTY-NOTICES.md", "sha256": "<实际SHA256>"},
    "SOURCE-OFFER.md": {"path": "SOURCE-OFFER.md", "sha256": "<实际SHA256>"},
    "source-offer.html": {"path": "source-offer.html", "sha256": "<实际SHA256>"},
    "REBUILD.md": {"path": "REBUILD.md", "sha256": "<实际SHA256>"},
    "INSTALL.md": {"path": "INSTALL.md", "sha256": "<实际SHA256>"}
  },
  "alpine": {
    "amd64": {"path": "alpine/amd64.zip", "sha256": "<实际SHA256>", "base_image": "alpine@sha256:<审核digest>"},
    "arm64": {"path": "alpine/arm64.zip", "sha256": "<实际SHA256>", "base_image": "alpine@sha256:<审核digest>"},
    "arm": {"path": "alpine/arm.zip", "sha256": "<实际SHA256>", "base_image": "alpine@sha256:<审核digest>"},
    "386": {"path": "alpine/386.zip", "sha256": "<实际SHA256>", "base_image": "alpine@sha256:<审核digest>"}
  }
}
```

源码模板遵守 [发布 CI 合同](release-ci.md) 的源码 ZIP 布局和完整 `SHA256SUMS`，包括目标 commit 的 application、实际 Go/npm 对应源码、原始声明、准确 `release-source.json` 和重建说明。application 中除 `static/out/` 外的文件集合及字节必须与准确 checkout 一致，其中 `application/docs/releases/v0.1.7.md` 必须等于该 commit 的说明 blob。`release-source.json` 仍只有 `schema`、`version`、`commit`、`platforms` 四个字段。Release Notes 是 application 的受跟踪输入，不是 `inputs.json.documents` 的第六份独立说明；五份说明、CSV 必须与独立输入一致。模板不能带上一轮的 `material-production.json` 或 `tool-inputs.json`。

模板可以保留历史前端输出供输入审查，但生产器会明确用这次真实生成的 `static/out/` 替换它；不会继承其旧前端哈希。其他目录、来源目录中的说明、重建脚本和来源记录须按准确候选完成审查，生产器不会猜测或自动修订它们。与前一批材料的 Go/npm 锁文件及工具版本相同时，可逐项核对来源和哈希后复用未变材料；应用源码、前端、版本、说明、生产记录和相关哈希必须重新生成。

`tool-inputs.json` 固定包含 `schema: 1` 和 `tools`；tools 必须有下表六项，每项结构为 `{"version":"<准确版本>","source":"<公开HTTPS来源>","sha256":"<审核的工具分发输入SHA256>"}`。来源不能含凭据、签名查询参数或片段。保留官方来源与校验记录，不能仅填写版本字符串。

| tools 键 | version |
| --- | --- |
| go | 1.27.3 |
| node | 24.18.0 |
| pnpm | 11.15.1 |
| python | 3.14.6 |
| go-licenses | v2.0.1 |
| ndk | r28c |

生产器实际检查前四项运行版本，并记录所用 Go、compiler、linker、Node、Python 可执行文件及 Go LICENSE 的 SHA-256。go-licenses 和 NDK 是审核后的许可证生成/重建工具输入；此入口不声称已运行这两个工具。来源归档校验、CSV 与实际依赖的对应审核及 NDK 环境准备分别保留其真实证据。

## 2. 生产、审核和打包

在准确候选 SHA 的干净 checkout 中准备锁定依赖。优先使用与 Ubuntu runner 一致的 Linux amd64 工具环境和 Git 文件字节；如果在 Windows 生产，必须同时满足 checkout 字节和后续 Ubuntu 前端逐字节比较。CRLF、平台依赖或前端输出差异会停止上传，不会自动规范化后放行。

依赖获取与生产分阶段。生产阶段使用已审核 Go 1.27.3，并设置子进程 `GOTOOLCHAIN=local`、`GOPROXY=off`、`GOFLAGS=-mod=readonly`；保留锁文件和校验。下面的变量须先填入已审核实际值，输出路径每次使用新目录：

```powershell
python -B scripts/release_materials.py produce --version $rcVersion --commit $rcCommit --inputs-json $reviewedInputs --inputs-sha $inputsSha --output $newMaterialsRoot
python -B scripts/release_materials.py audit --version $rcVersion --commit $rcCommit --materials $newMaterialsRoot --materials-sha $materialsSha
python -B scripts/release_materials.py pack --version $rcVersion --commit $rcCommit --materials $newMaterialsRoot --materials-sha $materialsSha --output $newBundlePath
```

`produce` 调用仓库中的前端入口，注入准确 `VITE_APP_VERSION`，保留 `static/out/README.md` 原字节，再核对源码未变。它重新生成应用源码 ZIP、完整源码校验和及 `materials.json`。源码 ZIP 新增 `tool-inputs.json` 和 `material-production.json`，后者记录版本、完整 SHA、commit 时间戳、输入清单和各输入哈希、实际工具、生产脚本字节及全部实际前端文件哈希。`materials.json` 和 `material-production.json` 均保持 schema 1，并新增必需的 `release_notes_path` / `release_notes_sha256`；缺字段、旧路径、错误哈希及源码包中替换的说明均拒绝。材料目录文件集合、11 目标矩阵和四份 OS 材料继续遵守原合同。

`audit` 要求准确 checkout、固定实际工具版本、有效材料和生产记录，并将当前实际前端与源码包逐字节比较。`pack` 先执行 audit，再创建保留全部审核字节的外层 ZIP，输出外层 SHA-256。原输入、历史候选和已有输出均不覆盖；生产失败留下的目录保留证据，下次使用新目录。

自动检查不替代许可证审核、实际依赖/replace 核对、Linux 前端工具来源、Go 1.27.3 复建/LGPL 再链接或四架构 APK 库存审核。后续 build 仍检查每个真实程序的模块源码 h1、前端、编译元数据和每份真实镜像的包库存。

## 3. 审核后上传为 Actions artifact

上传流程是 `.github/workflows/release-materials.yaml` 的 `prepare → download → materials`。它只允许本仓库 main 上的手动触发；输入包括准确 version/commit、暂存 draft Release ID、asset ID、外层 bundle SHA-256 和内部 `materials.json` SHA-256。

创建材料暂存 draft Release、上传 bundle 和触发 workflow 前，按具体目标、命令和影响取得该次授权。暂存对象采用 `release-materials-inbox-YYYYMMDD-HHMMSS-xxxxxxxx`，target_commitish 必须是完整候选 SHA；它不是候选版本 Release。附件名必须为 `release-materials-<version>-<full-SHA>.zip`。上传后回读 draft、target、asset ID、size、digest，填入 workflow 参数。GitHub CLI 不能直接把本地目录变成 Actions artifact；这个明确暂存步骤用于传递已审核字节。

示意命令需换成实际 ID/路径并获得该次授权后执行：

```powershell
gh release create $inboxTag --repo Ink-lotus/octopus-roam --draft --target $rcCommit --title $inboxTag --notes-file $reviewedInboxNotes
gh release upload $inboxTag $newBundlePath --repo Ink-lotus/octopus-roam
gh workflow run release-materials.yaml --repo Ink-lotus/octopus-roam --ref main -f version=$rcVersion -f commit=$rcCommit -f source_release_id=$inboxReleaseId -f source_asset_id=$inboxAssetId -f bundle_sha256=$bundleSha -f materials_sha256=$materialsSha
```

下载 job 为读取 draft 使用 `contents: write`，只执行固定目标 GET；其他 job 为 `contents: read`。凭据只发送到 api.github.com，跳转仅接受规定的 GitHub HTTPS 资产主机，签名 URL 不记录。输入 ZIP 先校验外层哈希、大小和严格路径集合，再校验内部材料。材料包中的任何脚本都不执行。

prepare 从准确 commit 解析说明 path/SHA，materials job 通过 `RELEASE_NOTES_PATH` / `RELEASE_NOTES_SHA256` 接收并再次核对。该 job 固定 Go 1.27.3、Node 24.18.0、pnpm 11.15.1、Python 3.14.6，在准确 SHA 重新生成前端并 audit；通过后上传唯一名为 `release-materials` 的 artifact，在 summary 记录 version、commit、说明 path/SHA、材料和 bundle 哈希。中间 bundle artifact 保留 1 天，最终材料保留 14 天。工作流不运行 release workflow，不创建候选 tag、RC Release 或镜像。

结束后必须回下载核对全部哈希，记录 run/attempt、artifact ID、说明 path/SHA、`materials.json` SHA-256 和保留时间。后续 `release.yaml` 的 `materials_run_id` 使用这个成功 run。源码、版本、说明或锁文件变化时保留旧证据，重验受影响范围后重新生成并审核材料、程序和镜像；报告变化不会自动改变冻结版本或 SHA。

## 4. 从 sealed artifact 准备验收目录

下载后保留完整 artifact（包括 bin、archives、materials、images、delivery 和 artifact.json），取得已审核的 artifact.json SHA-256 和材料 SHA-256。准确 checkout 中使用已校验的 Go 1.27.3：

```powershell
python -B scripts/release_acceptance.py prepare --artifact $downloadedArtifact --version $rcVersion --commit $rcCommit --artifact-sha $artifactSha --materials-sha $materialsSha --output $newAcceptanceLayout
python -B scripts/release_acceptance.py verify-layout --candidate $newAcceptanceLayout --version $rcVersion --commit $rcCommit --artifact-sha $artifactSha --materials-sha $materialsSha
```

prepare 先运行完整 verify，再核对源码、生产记录、全部实际程序的 Go/VCS/build ID/依赖来源，才从审核源码 ZIP 提取 application 和复制原始 bin/archives。只写新的 `build/release-local/` 子目录，不启动程序或数据库。派生 build-info.json 使用 schema 2 / role `derived-acceptance-layout`，保留准确版本/commit、原 artifact/material/source/build 哈希、说明 path/SHA、逐目标 Go 版本及完整源码清单；prepare 和 verify-layout 回执也携带说明绑定。它是布局转换记录，不继承任何旧数据库或产品验收结论。公开 `RELEASE-NOTES.md`、`BUILD.json`、`MATERIALS.json` 必须与各自审核原件一致，重新计算外层哈希不能放行替换内容。

两个现有入口均要求新的派生目录携带四项外部审核身份；每次先重新验证原 artifact 与派生字节。原 artifact 必须仍可访问。只读检查数据库驱动输入：

```powershell
pwsh -NoProfile -File scripts/prepare-database-acceptance.ps1 -Candidate $newAcceptanceLayout -OutputRoot $newDriverRoot -ExpectedVersion $rcVersion -ExpectedCommit $rcCommit -ArtifactSha256 $artifactSha -MaterialsSha256 $materialsSha -GoExecutable $reviewedGoExe -ValidateOnly
```

去掉 `-ValidateOnly`、加 `-SkipRehearsal` 可只测试/编译独立驱动；`-ModuleCache` 可指定已验证的现有缓存。源码、数据库业务包、驱动和正常停止 helper 都取自冻结来源。驱动记录实际 Go 版本和原 artifact 绑定；跳过演练明确记为 `not_run`。不带这两个开关会执行隔离 SQLite/产品启停演练，运行前仍需该范围的授权。真实 MySQL/PostgreSQL 仍需后续单独的 `--connect` 调用与实例授权。

产品业务/更新入口在单独授权后使用：

```powershell
node scripts/test-release-acceptance.mjs $newAcceptanceLayout $newRuntimeRoot $rcVersion $rcCommit $artifactSha $materialsSha
```

其中业务场景使用原程序；当前 loopback 更新场景从同源源码编译独立 overlay，以合成的 `v0.1.7-rc.1 → v0.1.7-rc.2` 验证更新机制，报告记录这一边界。它不能替代真实前一正式版本到本次候选的升级验收，也不会自动完成 Linux 容器验收。Windows 原生与 Linux amd64 Docker / Compose 两个正式支持目标须使用同一批准确产物完成真实旧程序升级、持久化恢复及功能联合回归；Linux 另验证数据卷权限、正常启停和同卷容器重建。候选原生更新助手的再次更新和失败恢复单独记录，WSLc 不再作为必验项。首次 Windows 手动迁移及回滚损失见 [升级说明](upgrade-r1.md)，C02 首次 Linux 开发验收及后续产物边界见[支持矩阵](support.md)。MySQL/PostgreSQL、其他平台和环境保持既有支持状态。

本版真实 v0.1.6 升级入口见 [v017 参数合同](../../scripts/acceptance/v017/README.md)，使用旧正式保留集的原始清单、delivery ZIP/BUILD 和镜像 tar，不要求已清理的旧外层包。Windows 原生助手另由该目录的 `native.py` 验证；不得将上面的合成 RC 更新当作真实升级。

`build-local.ps1` 默认生成 `v0.1.7-local.<timestamp>`，旧 `build-info.json` 路径仍保留历史兼容。开发 CI 继续接受其开发版本；未绑定说明或完整材料的本地构建不能封存、通过发布 verify，亦不能携带新 artifact 审核参数冒充新候选。
