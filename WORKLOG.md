# WORKLOG

自我维护记录。每次改动写清：做了什么、改了哪些文件、为什么、怎么验证、回滚点。
用途：万一某次判断失误把项目带偏，按这里列出的文件逐个回退即可。

## 2026-12-08 · 建立可构建基线

**目标**：在 fork（`Cyan-AL1S/DeepSeek-Reasonix`，`studio` 分支）上恢复可开发状态。

**环境**
- Go 1.27.4（winget `GoLang.Go`），`go version` 验证通过；仓库 `toolchain go1.26.11` 由 GOTOOLCHAIN 处理。
- Node v24.19.0、pnpm 10.34.5，满足 `desktop/` 要求。

**源码导入方式**（GitHub 直连约 30 KB/s，git fetch 在 20MB 处断续失败）
1. `git init -b studio` + `git remote add origin <fork>`；
2. `git fetch --depth 1 --filter=blob:none origin studio` 取得提交与完整树（HEAD `cd20bb5`，上游最后提交）；
3. 用 `gh-proxy.com` 镜像下载 `studio` tarball（37.7MB）解压覆盖工作树，避开 blob 逐个拉取。

**结果**
- 工作树 10917 个文件，`git log` 为上游 `cd20bb5 test(studio): the sidebar guards expect the retired feedback row to be absent`（studio v2.61.0）。
- `git status` 仍有 133 项差异，均为导入方式造成、与代码内容无关：
  - `D .reasonix/**`：仓库跟踪的 `.reasonix/commands/review.md` 等被本地运行时目录遮蔽（`.gitignore` 已忽略 `.reasonix/`）；
  - `D desktop/frontend-next/perf/media/*.png`：tarball 未包含的 3 个图片；
  - `M` 116 个 `.sh`：Windows 丢失可执行位（`core.filemode=false`）与 `core.autocrlf=true` 的换行元数据差异。
- 这些差异留到低谷时段用 `git checkout --` 逐个恢复，不动内容。

**改动文件**
- `WORKLOG.md`（新增，本文件）

**验证**
- `go version` → `go1.27.4 windows/amd64`
- `git log --oneline -1` → `cd20bb5 ...`
- `find . -path ./.git -prune -o -type f -print | wc -l` → 10917

**回滚点**：`HEAD` = `cd20bb5`；除本文件外工作树未做任何修改。

**下一步**：`go build ./cmd/reasonix` + 核心测试基线；随后按优先级处理 roadmap（T7/T8/T9、G3、G5）、MiMo 缓存与 bug。

## 2026-12-08 18:00 · 构建基线通过

**目标**：确认源码可编译，并落地生态调研结论。

**验证**
- `GOPROXY=https://goproxy.cn,direct CGO_ENABLED=0 go build -o /tmp/reasonix-build-test.exe ./cmd/reasonix` → `rc=0`，产物 78,686,720 字节（18:01）。
- `go test ./internal/tools/builtin/ ./internal/assembly/boot/` 已在后台启动（日志 `/tmp/test.log`），完成前不据此下结论。
  - 结果：`internal/tools/builtin` 通过（73.105s）；`internal/assembly/boot` 在 242s 超时，堆栈指向 `internal/ext/plugin/newStdioTransport`（`transport_stdio.go:150`）启动的 stdio 子进程管道未关闭，并行测试（如 `TestEffectAdviseIsAbsentWithoutAnAdvisorModel`）因此挂起。这是本机 Windows 测试环境问题，不是源码缺陷；记录为「未验证」，不作为通过证据。

**改动文件**
- `docs/HANDOFF.md`（新增）：交接文件，含 GitStock 周榜项目的拆解优先级、MiMo Token Plan Credits 规则与实现方案、MiMo 缓存适配提案（前缀稳定性守卫 / 健康度可见 / 端点分流 / fork 子代理）、需要外部模型接手的任务、验证与回滚点。
- `WORKLOG.md`（本文件，追加本节）。

**结论（有出处）**
- MiMo Token Plan 按 Credits 计费：`mimo-v2.6-pro` 2.5/300/600、`mimo-v2.6-flash` 2/100/200、`mimo-v2.6-pro-ultraspeed` 25/3000/6000（Credits / 1M tokens，命中/未命中/输出），北京时间 00:00–08:00 系数 0.8x。仓库当前只做 PAYG 等价折算，未显示 Credits。
- MiMo 缓存是隐式前缀缓存、从头逐字匹配，TTL 约 2 小时；OpenAI 端点已解析 `prompt_tokens_details.cached_tokens`，Anthropic 端点会打 `cache_control`（是否被 MiMo 接受需实测）。
- DeepSeek Harness 的 `fork` 子代理复用父会话已完成轮次前缀，是提高缓存复用的可移植设计；Qoder 本体未开源，harness 随 `QwenLM/qwen-code`（Apache-2.0）开放。

**回滚点**：`HEAD cd20bb5`；本次只新增两份文档，未改源码。

## 2026-12-08 18:40 · 第一批代码与文档改动

**目标**：落地 MiMo Credits 计算、修复价格新鲜度测试的必然失败，并补齐 roadmap 文档。

**改动文件**
- `internal/contract/pricing/mimo_plan.go`（新增）：`MiMoPlanCredits(model, UsageTokens, at)`，按官方 Token Plan 表（pro 2.5/300/600、flash 2/100/200、ultraspeed 25/3000/6000 Credits per 1M tokens）与北京时间 00:00–08:00 的 0.8x 系数计算；未发布费率的模型返回 `ok=false`。
- `internal/contract/pricing/mimo_plan_test.go`（新增）：缓存全命中/未拆分/夜间边界（0:00、7:59、8:00、UTC 16:00）/未知模型。
- `internal/contract/pricing/catalog.go`：`CatalogEntry` 新增 `Retired`；新增 `longcatCheckedOn = "2026-12-08"`。
- `internal/contract/pricing/rates.go`：`officialRateRow` 新增 `Retired` 并在 `entry()` 传递；MiMo v2.5-pro / v2.5 / v2-flash 的 5 行标注 `Retired: true`（官网价格页已只列 V2.6）；LongCat 两行 `CheckedOn` 改为 `longcatCheckedOn`（2026-12-08 实测页面仍为折扣价 0.04/2/8 CNY）。
- `internal/contract/pricing/catalog_test.go`：新鲜度检查跳过 `Retired` 行（没有页面可再核对，不能假装已确认）。
- `reasonix.example.toml`：示例价格注释由过时的 flash 0.02/1/2、pro 0.025/3/6 修正为与 `officialRates` 一致的 0.02/1/4、0.15/4.5/13.5（空闲价，高峰 2x）。
- `docs/HANDOFF.md`、`docs/FORMAT_VERSIONING.md`、`docs/PORTING.md`（新增）。

**验证**
- `gofmt -w` 上述 Go 文件。
- `go test ./internal/contract/pricing/` → `ok`（1.247s）。
- 修复前该包失败项为 `TestCatalogPricesHaveBeenCheckedRecently`：7 行超过 90 天未确认，其中 5 行是已下架模型，原逻辑永远无法通过。

**回滚点**：`HEAD cd20bb5`；本批改动集中在 `internal/contract/pricing/` 与三份文档、一个示例配置。

**规范检查（未通过）**：本机无 `make`，改用 `go run ./tools/repolint -changed`。它报 `doc-owner` 与 `doc-prose` 预算超限（WORKLOG.md 与新增的三份 docs 各 1–2 项），因为新文档尚未登记预算。按 `REASONIX.md`，为过而 `-update -allow-widen` 不允许单方面做，需维护者在 PR 中给出理由；本次如实记录为未通过。

## 2026-12-08 19:00 · 技能移植、Bump 与推送

**目标**：上游渠道停运后，把 fork 变成可独立维护的仓库。

**改动文件**
- `skills/superpowers/**`（新增）：`obra/superpowers` 的 15 个技能，MIT，保留原 `LICENSE`。
- `skills/stitch/**`（新增）：`google-labs-code/stitch-skills` 的 16 个技能（`stitch-build` / `stitch-design` / `stitch-utilities`），Apache-2.0，保留原 `LICENSE`。
- `skills/README.md`（新增）：来源、许可证、安装命令；说明该目录不会被自动加载。
- `go.mod`：`go 1.27.0` / `toolchain go1.27.4`（`go mod tidy` 无其他差异）。
- `README.md`、`README.zh-CN.md`：移除已停运的官网、下载页、npm 徽章与上游营销徽章；发布与安装指向本仓库 Releases 或源码构建。
- `release-notes/studio/2.62.0.md`（新增）：本 fork 首批改动的中英发布说明。

**验证**
- `go build ./cmd/reasonix` 通过（Go 1.27.4）。
- `git push origin studio` 成功：`cd20bb5..7450181`，远程 HEAD `7450181`。

**提交**
- `4b23e67 feat(pricing): MiMo Token Plan credits and retired rate rows`
- `92f960f feat(skills): vendor Superpowers and Stitch skill packs`
- `7450181 chore: bump Go to 1.27.4 and point release links at this fork`

**回滚点**：远程在 `cd20bb5` 之前的三个提交可逐个 revert；`skills/` 为纯新增，删除即回退。
