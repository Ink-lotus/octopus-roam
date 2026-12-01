# v0.1.7 验收入口与参数合同

本目录和 `../backup/product_v017.py` 为真实 **v0.1.6 → v0.1.7** 准备版本独立入口。`v016/`、`backup/product_v016.py` 固定的 v0.1.5→v0.1.6 和 `backup/product.py` 固定的 v0.1.2/v0.1.3 专项保留原字节。这里的生成、参数验证和合成测试不代表任何发布产物已经验收。

本版选用准确 `v0.1.7`，候选为 `publish=false`。入口要求显式传入版本、完整 SHA、artifact.json SHA-256、materials.json SHA-256、平台、fixture、新输出目录与真实旧版保留集。RC 虽可进入发布合同，但本版入口只接受选定的 v0.1.7；改选 RC 必须先修改并重新审核这些源码和材料。

## 真实旧版保留输入

本机保留集为 `D:/tool/AI/octopus-roam/artifacts/releases/v0.1.6/`。旧外层包、`bin/`、`archives/` 和根 `build.json` 已清理；不能为满足旧入口而伪造这些文件。新入口只读取下列真实保留成员，以原始 `artifact.json` 的固定摘要验证文件字节：

| 身份 | 准确值 |
| --- | --- |
| 旧版本 / commit | v0.1.6 / `e3418d55c787a7e67b4579380876fa5d512d31e2` |
| `artifact.json` SHA-256 | `c6643a4919d71910119b29fafc2e3191611bfe83111e5f13632b53741cc7eb80` |
| `delivery/BUILD.json` SHA-256 | `411ae8f08bf5d6ce86b5a8ffa6719ae44b6375ed9a9b047b6c4340c221f9c72d` |
| `delivery/octopus-roam-windows-amd64.zip` SHA-256 | `5d6bbcb500462ecf2d36b00d07920354f26ca3d4011d34f6511226344ea6062e` |
| Windows EXE SHA-256（ZIP 内） | `77522181a68c86ea4c0a3aaaee03df28482531fe9c913132edac674a13a32d02` |
| `images/amd64.tar` SHA-256 | `ea0af210e294a0f7a00321487f2b953c4719ae99b63587f8f9b0bad4aa277621` |
| Linux amd64 config ID | `sha256:0504082cb44210fd3fb9053e005b8a409bd703f3c02b2a265682714d563ca6b4` |

还须有 `delivery/SHA256SUMS`、`delivery/IMAGE-MANIFEST.json`、`delivery/MATERIALS.json` 和 `delivery/RELEASE-NOTES.md`，全部核对原清单。Linux 可复制这些元数据和 amd64 tar 为最小只读输入；Windows 复制元数据和正式 ZIP。这些是保留材料子集，不声称重新取得完整旧 artifact。Docker 实际加载 ID 可以为该 tar 的 config 或已校验 OCI 身份，入口还比较实际 RootFS 层摘要；浮动标签不能作为参数。

## Fixture 与源码检查

Go 1.27.3、Python 3.14.6；使用现有锁定依赖，子进程设置 `GOTOOLCHAIN=local`、`GOPROXY=off`、`GOFLAGS=-mod=readonly`。在准确源码根目录执行，输出目录为尚不存在的新路径，父目录须存在：

```powershell
go run ./scripts/acceptance/v017 --output <NEW_FIXTURE_DIRECTORY>
go run ./scripts/acceptance/v017 --check --output <FIXTURE_DIRECTORY>
go test -count=1 ./scripts/acceptance/v017
go test -tags=jsoniter -count=1 ./scripts/acceptance/v017
python -B -m unittest discover -s scripts/tests -p 'test_release_v017*.py' -v
```

Linux 使用相同 Go 命令及 `python3 -B`。生成器不打开数据库；Go fixture 测试会在测试临时目录内创建 SQLite，调用实际导入/导出两次，并检查归档、字段、版本与重放。Python 入口测试也使用临时 SQLite 检查升级摘要；执行前取得该隔离写入范围授权。临时目录应位于本轮 `build/`，测试框架会清理自己创建的临时文件。

共29份合成 JSON，manifest 记录准确摘要，`--check` 对比原字节并拒绝缺项、多项或已有目录覆盖：

| 集合 | 范围 |
| --- | --- |
| `dump-1000`～`dump-1008` | 每个历史内容版本只使用当时合法功能；1007 启用路径去重，1008 启用 Gemini |
| `no-archives-1004`、`format1-1006`、`key-only-1006`、`notify-only-1006` | 保留无扩展、单种归档、独立 Key/通知触发边界 |
| `path`、`gemini-channel`、`gemini-grant`、`combined` × `none`/`format1`/`both` | 路径独立、渠道/授权各自 Gemini 位及共同使用，与归档和扩展冷却共存 |
| `key-only`/`notify-only` × 1007/1008 | Key 作用域和通知各自与新内容、两种归档共存 |

格式2的 MySQL DOUBLE/PostgreSQL REAL/NULL/负零是合成原始类型证据；这不代替 S02 的真实 MySQL 8.4/PostgreSQL 18 opt-in 专项。S02 可以继续使用未修改的 `../v016/source.py` 执行完整源码检查（它的附加生成阶段仍检查历史 v016 fixture），并显式执行上面的 v017 检查；`../v016/server.py` 的真实服务器专项可按准确 SHA 与新输出参数复用，名称不代表产品版本。

## 实际产品入口

先按 [材料入口](../../../docs/reference/release-materials.md) 使用完整本版 artifact 生成并核验派生目录。下列占位符必须用 S04 的真实回执替换；不能填写起点 SHA 或构造候选。执行目录必须为 `<EXACT_SOURCE_CHECKOUT>`，源码字节必须与该 commit 一致；输出放在源码 checkout、候选、旧保留集和 fixture 之外的新独立目录。

```powershell
python -B scripts/acceptance/backup/product_v017.py --repository <EXACT_SOURCE_CHECKOUT> --candidate <VERIFIED_LAYOUT> --version v0.1.7 --commit <FINAL_SHA> --artifact-sha <ARTIFACT_JSON_SHA256> --materials-sha <MATERIALS_JSON_SHA256> --previous-retention <REAL_V016_RETENTION> --previous-manifest-sha c6643a4919d71910119b29fafc2e3191611bfe83111e5f13632b53741cc7eb80 --platform windows --fixtures <FIXTURE_DIRECTORY> --output <NEW_WINDOWS_OUTPUT> --validate-only
```

`--validate-only` 不创建输出、不启动应用、不写数据库，只报告 `actual_product_acceptance=not_run`；它会用现有 Go 缓存核验 fixture。实际执行时取得新目录文件/数据库写入和产品启停授权，再把 `--validate-only` 换为 `--allow-isolated-write`。不要在用户真实安装目录运行。

Linux Docker/Compose 在 Linux amd64 Docker Engine 主机的准确 checkout 中执行：

```bash
python3 -B scripts/acceptance/backup/product_v017.py --repository <EXACT_SOURCE_CHECKOUT> --candidate <VERIFIED_LAYOUT> --version v0.1.7 --commit <FINAL_SHA> --artifact-sha <ARTIFACT_JSON_SHA256> --materials-sha <MATERIALS_JSON_SHA256> --previous-retention <REAL_V016_RETENTION> --previous-manifest-sha c6643a4919d71910119b29fafc2e3191611bfe83111e5f13632b53741cc7eb80 --platform docker --image <CURRENT_IMMUTABLE_LOADED_ID> --previous-image <REAL_V016_IMMUTABLE_LOADED_ID> --fixtures <FIXTURE_DIRECTORY> --output <NEW_LINUX_OUTPUT> --allow-isolated-write
```

镜像须已按摘要加载，入口使用 `--pull never`。数据库、模拟上游和通知都为本轮回环输入；容器采用 host network、应用 UID10001、宿主核验用户 GID、0770 的新数据目录。Compose 读取准确候选的部署文件，使用本轮 override 后实际核对 config、启停、恢复和重建。结束时只停止并移除本轮名称/标签匹配的容器，不删除数据、镜像或证据；此容器清理也须在执行授权内。

入口依次验证：真实 v0.1.6 启动、导入合法1006、普通/SSE请求、正常停止及完整运行目录快照；候选从副本升级，逐列保留旧业务数据、新列默认false、旧双层`/v1/v1/`和原三协议；29份 fixture 各空库恢复、重复导入、字段保真及重启；路径/Gemini/冷却/两种归档组合加密导出，空库恢复、重放、错密码和冲突不改数据；真实 v0.1.6 分别拒绝实际导出的1007/1008密文且数据不变，旧程序配合升级前副本回退。Linux 另执行实际卷权限、同卷重建与Compose。

加密导出只调用产品密码POST接口。原始密文留在各runtime，辅助程序通过stdin接收合成口令并复用`op.DecryptBackup`，证据只记录摘要、命令与退出码。恢复比较覆盖DBDump的16张表；最近模型刷新诊断表不属于备份，生命周期/拒绝检查仍比较完整业务状态。升级专用摘要只剔除已单独断言为false的新增`merge_v1_path`列，其他旧列、额外schema或数据变化均会被发现。

## Windows 原生助手

实际产品入口成功后，使用其完整旧版快照和相同候选：

```powershell
python -B scripts/acceptance/v017/native.py --repository <EXACT_SOURCE_CHECKOUT> --candidate <VERIFIED_LAYOUT> --version v0.1.7 --commit <FINAL_SHA> --artifact-sha <ARTIFACT_JSON_SHA256> --materials-sha <MATERIALS_JSON_SHA256> --previous-retention <REAL_V016_RETENTION> --previous-manifest-sha c6643a4919d71910119b29fafc2e3191611bfe83111e5f13632b53741cc7eb80 --platform windows --fixtures <FIXTURE_DIRECTORY> --product-evidence <PASSED_WINDOWS_PRODUCT_OUTPUT> --output <NEW_NATIVE_OUTPUT> --allow-isolated-write
```

该入口执行实际cmd菜单1/3/0、真实旧助手升级到候选、候选父进程/候选助手再次应用相同准确候选，以及端口冲突后旧程序恢复；保持真实进程路径/PID/创建时间校验和正常停止，还保留状态文件读句柄竞争检查。再次更新是实际helper机制演练，不声称公开版本检查提供相同版本的升级。它不注册登录任务、不注销用户；实际重新登录仅在相关变化或异常触发时另行授权执行。

## 后续证据边界

S01 只准备源码、fixture和入口测试。S02 执行最终SHA的完整源码/平台门禁；S05/S06 使用S04实际产物执行这里的产品/原生入口，另补 Gemini 模拟上游原生与跨协议普通/SSE/工具矩阵、渠道预览/探测一致性、代理连接和流尾、Logo深浅色/减少动态效果/缓存以及原生Codex CLI。可选 `--hold-for-browser` 只提供真实产品UI停留点，按v017 fixture名准备实际动作及证据；它不能自动验证上述UI场景。

真实Google专项按本版决定延期，历史503保留。`summary.json`、`checks.json`、`commands.jsonl`、HTTP/导出摘要及完整快照清单记录真实结果；未运行项目保持`not_run`。任何失败都保留原日志，不把参数核验或合成fixture检查写成产品通过。Notes唯一来源是最终commit的`docs/releases/v0.1.7.md`原始Git blob。
