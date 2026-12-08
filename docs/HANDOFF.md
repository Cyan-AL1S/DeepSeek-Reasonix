---
owner: @esengine
backup: @SivanCola
status: draft
reviewed: 2026-12-08
---

# HANDOFF — 2026-12-08

给下一位接手者（人或模型）的交接。当前基线与结论都在这里；每条结论都标了出处或验证方式。

## 0. 当前基线

- 仓库：`Cyan-AL1S/DeepSeek-Reasonix`，分支 `studio`，HEAD `cd20bb5`（上游 v2.61.0 最终提交，2026-11-12 停更）。
- 工具链：Go 1.27.4（`C:\Program Files\Go`）、Node 24.19.0、pnpm 10.34.5。
- 构建：`GOPROXY=https://goproxy.cn,direct CGO_ENABLED=0 go build -o /tmp/reasonix-build-test.exe ./cmd/reasonix` 通过（rc=0，产物约 78MB）。
- 核心测试：`go test ./internal/tools/builtin/ ./internal/assembly/boot/` 在后台运行，结果见 `/tmp/test.log`。
- 工作树有 133 项与上游提交的元数据差异（Windows 丢失 `.sh` 可执行位、3 个 perf 图片不在 tarball、`.reasonix/` 被本地运行时目录遮蔽）；不影响构建，低谷时用 `git checkout --` 恢复。
- 导入方式（GitHub 直连约 30 KB/s）：blobless fetch 拿提交与树 + `gh-proxy.com` 镜像拉 37.7MB tarball 解压。详见 `WORKLOG.md`。

## 1. 榜单项目拆解建议（GitStock 2026-12-07 周榜）

按与 Reasonix 的相关度排序。"拆"= 移植格式/协议/实现，不是整仓引入。

| 优先级 | 项目 | 仓库 | 可拆的东西 | 落点 |
| --- | --- | --- | --- | --- |
| P1 | Superpowers | `obra/superpowers` | Agent Skills 框架与开发方法论（头脑风暴→TDD→分支评审），纯 Markdown/Shell | `internal/ext/skill` 的模板与 `.reasonix/skills` 示例；先核对许可证再复制文本 |
| P1 | Stitch Skills | `google-labs-code/stitch-skills` | Agent Skills 开放标准的目录结构、`SKILL.md` 元数据约定 | 校验 `internal/ext/skill` 的发现/加载是否容忍其字段；补兼容测试 |
| P1 | Claude-BugHunter | `elementalsouls/Claude-BugHunter` | 85 个漏洞技能 + 16 个斜杠命令的分类与提示词 | `security_review` 子代理的技能包来源；先做索引按需加载，避免撑大前缀 |
| P2 | Orca | `stablyai/orca` | 多 CLI agent 编排、独立 git worktree 隔离、统一追踪界面 | `internal/platform/worktree` 与 delegation 的并行调度；Studio 的进程/任务面板 |
| P2 | OpenUI | `thesysdev/openui` | 生成式 UI 的流式语言（OpenUI Lang）与组件协议 | Studio 流式渲染的长期方向，短期只做调研结论 |
| P2 | awesome-design-md | `VoltAgent/awesome-design-md` | 各品牌 `DESIGN.md` 的写法与注入方式 | 设计类技能/前缀素材；注意上下文成本，按需加载 |
| P3 | diagram-design | `cathrynlavery/diagram-design` | 54 种图表类型、自包含 HTML+SVG 生成规则 | `chart` 工具与 research-diagram 技能的补充 |
| P3 | last30days-skill | `mvanhorn/last30days-skill` | 跨平台检索的工作流编排 | `websearch` 技能的示例 |
| P4 | AutoClip | `zhouxiaoka/autoclip` | MCP server 的封装方式 | 仅参考，不引入视频能力 |
| — | CrossDesk | `kunkundi/crossdesk` | 与 coding agent 无关 | 不拆 |

拆解原则：技能只搬"结构与判断"，不搬大段提示词；每个移植都要有加载/触发测试，并确认不改变 cache-stable 前缀。

## 2. MiMo Token Plan Credits

**可以算**，官方规则已抓取（`https://mimo.mi.com/docs/zh-CN/price/token-plan`，2026-12 版）：

| 模型 | 输入（缓存命中） | 输入（未命中） | 输出 | 单位 |
| --- | --- | --- | --- | --- |
| `mimo-v2.6-pro` | 2.5 | 300 | 600 | Credits / 1M tokens |
| `mimo-v2.6-flash` | 2 | 100 | 200 | Credits / 1M tokens |
| `mimo-v2.6-pro-ultraspeed` | 25 | 3000 | 6000 | Credits / 1M tokens |

- 夜间优惠：北京时间 00:00–08:00（UTC 16:00–24:00）消耗系数 0.8x。
- 套餐额度：Lite 41 亿 / Standard 110 亿 / Pro 380 亿 / Max 820 亿 Credits（月）。
- 仓库现状：`internal/contract/pricing/rates.go` 里 Token Plan 模型用 `BillingModeSubscriptionEquivalent`，按 PAYG 人民币价折算，**不显示 Credits**。

建议实现（最小、可验证）：
1. 新增 `internal/contract/pricing/mimo_plan.go`：
   - `mimoPlanRates` 表（上面三行）；
   - `MiMoPlanCredits(model string, u UsageTokens, at time.Time) (float64, bool)`，按 `CacheSplit()` 取 hit/miss，乘夜间系数；
   - 单元测试覆盖：缓存全命中、全未命中、混合、夜间跨 UTC 边界、未知模型。
2. 展示层：在 `usagereport`/`LastUsage` 已有的 token 拆分旁加一行 "MiMo Credits"；先落 CLI `/usage`，再接 Studio（wire 字段需同步 `tools/repolint/wireparity.go` 登记）。
3. 不做的事：不要改 `CostQuote` 的货币语义（Credits 不是货币），也不要把 credits 写进 `officialRates` 的人民币价。

## 3. MiMo 单独适配 + 缓存方案（提案）

**事实**
- MiMo 的缓存是隐式前缀缓存，按"从头逐字匹配"计费；官方宣称主流 harness 下服务端命中率平均 93%、高强度 95%+（`mimo.mi.com` 推理优化文）。
- TTL 实测约 2 小时（第三方测试：90min 仍命中、123min 失效）。
- OpenAI 兼容端点：仓库已解析 `prompt_tokens_details.cached_tokens`（`internal/model/openai/openai.go:1026`），命中率可统计。
- Anthropic 兼容端点：仓库对非 DeepSeek 端点会打 `cache_control` 断点（`internal/model/anthropic/anthropic.go:408`），包括 MiMo；但社区报告 MiMo 的 Anthropic 端点曾忽略 `cache_control`（XiaomiMiMo/MiMo issue #53），是否已修复需实测。

**方案（按代价从小到大）**
1. **前缀稳定性守卫（先做）**：给 MiMo 端点加一个请求级断言测试——同一会话两轮请求，`tools` + `system` 字节完全一致，只有尾部新增。已有 `realcache_test.go` 可扩展；这是所有缓存收益的前提。
2. **缓存健康度可见**：usage 报告已有 `CacheHitTokens` / `CacheMissTokens` / `ColdStart`；增加 MiMo 专属读数（命中率、冷启动占比），低于阈值时在 `/usage` 或 doctor 里提示"前缀可能被破坏"，而不是静默。
3. **端点分流**：
   - OpenAI 端点：保持隐式缓存，不打任何额外标记；
   - Anthropic 端点：先实测 `cache_control` 是否产生 `cache_read_input_tokens`。若无效，去掉断点（减少无效字段）；若有效，保留并加回归测试。
4. **子代理复用前缀（中期）**：移植 DeepSeek Harness 的 `fork` 子代理思路——子会话只继承父会话已完成轮次的前缀，tools/system 逐字节一致，从而命中同一段缓存；可续子代理会多出工具/提示词段落而破坏前缀，需保持 one-shot 或把新增内容放到尾部。
5. **TTL 感知（可选）**：会话空闲超过 2 小时后，下一轮必然冷启动；UI 可提示，但不要为此改写历史（改写只会更糟）。

**不建议**：为了命中缓存去改 compaction 策略本身；先测量，再决定阈值。

## 4. 需要外部模型接手的活

1. **MiMo Anthropic 端点实测**（需要 API key，两次请求）：确认 `cache_control` 是否生效、`cache_read_input_tokens` 是否返回；据此决定方案 3。
2. **技能包批量移植**（Superpowers / Claude-BugHunter / Stitch Skills）：文本量大、重复性高，适合子代理或 GPT 批量生成后再由本项目做加载测试。
3. **Studio 的 Credits/缓存 UI**：`desktop/frontend-next` 需要新增字段并同步 wire parity。
4. **T7/T8/T9 的 Windows 手工检查**：IME 候选窗、Alt+V 截图粘贴、npm/brew 本地安装，需要 GUI 环境。

## 5. 验证与回滚

- 构建：`make build` 或上面的 `go build` 命令。
- 改动前：`gofmt -w . && go vet ./... && make lint`（CI 同款）。
- 局部验证：`make check`（只看本次改动）；核心包测试见 `REASONIX.md` 的 pre-push 清单。
- 回滚点：`HEAD cd20bb5`；本次只新增 `WORKLOG.md` 与本文件，未改任何源码。

## 6. roadmap T7/T8/T9 现状

- **T7（Windows 手工检查）**：未做，需要 GUI 人工执行。清单：IME 候选窗位置是否跟随输入框、`Alt+V` 截图粘贴是否可用、无伪控制台时是否给出说明而非“shell 启动失败”、Cygwin/MSYS 终端是否提示界面不可用。行为说明见 `docs/CLI.zh-CN.md:514`。
- **T8（npm / Homebrew 本地安装测试）**：
  - npm 已验证：`cd npm && node build.mjs v2.61.0`（dry run，rc=0）生成 6 个平台包；主包版本 `2.61.0`，`optionalDependencies` 全部同步；`npm/.stage/cli-win32-x64/bin/reasonix.exe --version` → `reasonix v2.61.0`。未执行 `--publish`。
  - Homebrew cask 需要 macOS 环境，未验证。
- **T9（README 渠道更新）**：被 GA 门禁阻塞。`ROADMAP.md` 的 G1/G3/G4/G5 仍未完成，而 T9 的前提是“切换发布”，把 npm/Homebrew 指向 2.x。当前 `README.md` / `README.zh-CN.md` 对 1.x 与 2.x 渠道的描述与现状一致，不应提前修改。
