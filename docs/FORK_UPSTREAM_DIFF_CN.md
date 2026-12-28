# Fork 与上游功能差异维护台账

## 2026-12-28 发版 v0.2.48

- annotated tag `v0.2.48` 指向已推送默认分支的 `8a619433c307a2ed8f085a8baa9734167546dcc0`（`chore: 准备发布 v0.2.48`），在 v0.2.47 之上包含下方图片输入换号修复（`95e7629ed`，#7）与 v0.2.47 发布记录；版本源为 `0.2.48`。
- 精确发布提交的 [CI](https://github.com/DoodleXu/sub2api/actions/runs/52281777895)、[Security Scan](https://github.com/DoodleXu/sub2api/actions/runs/52281777879) 和 [Release](https://github.com/DoodleXu/sub2api/actions/runs/52284285487) 全部成功；推送 tag 前用 `tools/verify_release_candidate.sh` 与 `tools/verify_release_tag.sh` 核验。
- [GitHub Release](https://github.com/DoodleXu/sub2api/releases/tag/v0.2.48) 于北京时间 2026-12-28 19:25:57 正式发布，非草稿、非预发布，且为仓库 latest，在线更新可直接获取。附件为 `checksums.txt` 和 `sub2api_0.2.48_linux_amd64.tar.gz`；安装包 SHA-256 与校验文件、GitHub asset digest 一致：`8b01155db3c843ee70f99d8d8efd30d8a6b4cf0f6944a5c70e08873bf7e24e21`。
- GHCR `ghcr.io/doodlexu/sub2api` 的 `:0.2.48`、`:0.2.48-amd64`、`:latest` 均为 `sha256:bbf946c8cfca3de61ba27a1266a3656bd1bf32e5afad1e26d28d5fc26955a771`；镜像为 Linux/amd64，version/revision 标签匹配发布版本与提交。
- 下载包内二进制为 Go 1.27.5 构建的 Linux/amd64 静态 ELF，嵌入正确的 vcs.revision（`vcs.modified=false`）；SHA-256：`80da77ac436b6d03b3158b24c23dca65e04b794cc9012bcb301561a7b85342e9`。本轮未在隔离环境运行镜像或二进制 `-version`。
- 本版相对 v0.2.47 无数据库迁移、无新增配置项。图片输入换号尚未用真实账号验证。本轮未更新生产服务器。

## 2026-12-28 图片输入不支持时自动换号

- 现象：同组混有不支持图片的第三方中转账号时，上游返回 400 `Image input is not supported yet`，网关直接下发给客户端，不尝试同组其他账号。
- fork 差异：新增 `openai_image_input_unsupported.go`，仅按上游错误信息字段匹配明确的“不支持图片输入”措辞；图片格式、尺寸、URL 等请求错误仍原样返回，不换号。
- 覆盖 OpenAI 网关的 Responses（含透传）、Chat Completions（含 raw）、Messages，以及 WebSocket 首轮；沿用原换号次数上限。
- 只换号，不冷却或停用账号、不计入调度失败，也不在同账号重试（包括池模式）；账号自定义的临时停调规则对该错误不生效，纯文本请求仍可使用该账号。
- 最后一个尝试的账号仍不支持图片时，返回上游原始 400 信息；Messages 与已开始的 SSE 流同样保留该信息，WebSocket 先收到 `error` 事件再以 1008 关闭。
- 未覆盖：Grok 平台、WebSocket 透传模式与后续 turn，以及 HTTP 200 流内 `response.failed` 形式的同类错误。
- 同步上游时须保留换号判定、透传判定、账号副作用豁免、调度失败豁免和耗尽响应的接入点。无数据库迁移、无新增配置项。尚未用真实账号验证，已随 v0.2.48 发布。

## 2026-12-27 发版 v0.2.47

- annotated tag `v0.2.47` 指向已推送默认分支的 `44b5096429f267f3085f118ae113bc12d03dc35c`（`chore: 准备发布 v0.2.47`），在 v0.2.46 之上包含下方 Magpie 一键导入（`cdff29d3f`）与 v0.2.46 发布记录；版本源为 `0.2.47`。
- 精确发布提交的 [CI](https://github.com/DoodleXu/sub2api/actions/runs/51987149660)、[Security Scan](https://github.com/DoodleXu/sub2api/actions/runs/51987149659) 和 [Release](https://github.com/DoodleXu/sub2api/actions/runs/51988793938) 全部成功；推送 tag 前用 `tools/verify_release_candidate.sh` 与 `tools/verify_release_tag.sh` 核验。
- [GitHub Release](https://github.com/DoodleXu/sub2api/releases/tag/v0.2.47) 于北京时间 2026-12-27 02:24:23 正式发布，非草稿、非预发布，且为仓库 latest，在线更新可直接获取。附件为 `checksums.txt` 和 `sub2api_0.2.47_linux_amd64.tar.gz`；安装包 SHA-256 与校验文件、GitHub asset digest 一致：`2b703b53dfef7efa55dc48bb044206207fb4df7aa3f911254ccac1b22a2fd612`。
- GHCR `ghcr.io/doodlexu/sub2api` 的 `:0.2.47`、`:0.2.47-amd64`、`:latest` 均为 `sha256:6b249e02742424d0b955343d06e2eaa86018fc5985df0f0815343c6ddc4138a3`；镜像为 Linux/amd64，version/revision 标签匹配发布版本与提交。
- 下载包内二进制为 Go 1.27.5 构建的 Linux/amd64 静态 ELF，嵌入正确的 vcs.revision（`vcs.modified=false`）；SHA-256：`fdb0c8d98aa8a9a2311ec45f7f8728e79b82cbf0799ab412299b016eadf07164`。本轮未在隔离环境运行镜像或二进制 `-version`。
- 本版无后端逻辑改动、无数据库迁移、无新增配置项。Magpie 导入未在真实客户端实测；已知限制：Magpie 只接受 HTTPS 地址（本机与内网除外），名称最多 80 字符，而“站点名 - 密钥名”未截断。本轮未更新生产服务器。

## 2026-12-26 API Key 一键导入 Magpie

- fork 差异：API Keys 页面在“导入到 CCS”旁新增“导入到 Magpie”，经 `magpie://import` 唤起本机 Magpie，由用户在 Magpie 内确认后保存。链接由 `frontend/src/utils/magpieImport.ts` 生成，格式见 <https://usemagpie.ai/docs/import>。
- 按分组平台只下发网关实际提供的协议地址：Anthropic、Gemini 用各自原生协议；OpenAI 与 Composite 用 Responses + Chat Completions，分组开启 Messages 调度时再加 Anthropic；Antigravity 走 `/antigravity` 专用路由；其余平台三种协议都给。TypeSafe 分组只有 `/v1/systemone`，不显示该按钮。
- 必须显式传 `id`（域名 + 密钥 ID）：Magpie 无法从纯中文名称生成 id，且同 id 会互相覆盖；重复导入同一密钥则更新原条目。
- 该按钮不受 `hide_ccs_import_button` 控制。CCS 与 Magpie 共用 `KeysView.vue` 的 `openImportDeeplink` 唤起及未安装提示。无后端改动、无数据库迁移、无新增配置项，已随 v0.2.47 发布。

## 2026-12-26 发版 v0.2.46

- annotated tag `v0.2.46` 指向已推送默认分支的 `c139ee88092c4aa3f49f9d0d4bdbd302116fa0c8`（`chore: 准备发布 v0.2.46`），在 v0.2.45 之上包含下方 WebSocket 换号修复（`fa16e0191`）；版本源为 `0.2.46`。上方的 Magpie 导入不在本版内。
- 精确发布提交的 [CI](https://github.com/DoodleXu/sub2api/actions/runs/51921299971)、[Security Scan](https://github.com/DoodleXu/sub2api/actions/runs/51921300051) 和 [Release](https://github.com/DoodleXu/sub2api/actions/runs/51925041704) 全部成功；推送 tag 前用 `tools/verify_release_candidate.sh` 与 `tools/verify_release_tag.sh` 核验。
- [GitHub Release](https://github.com/DoodleXu/sub2api/releases/tag/v0.2.46) 于北京时间 2026-12-26 17:04:25 正式发布，非草稿、非预发布，且为仓库 latest，在线更新可直接获取。附件为 `checksums.txt` 和 `sub2api_0.2.46_linux_amd64.tar.gz`；安装包 SHA-256 与校验文件、GitHub asset digest 一致：`3c2f01e38dbbf953926d7129ac4469207458af06fdfb6da3e0c408455194f874`。
- GHCR `ghcr.io/doodlexu/sub2api` 的 `:0.2.46`、`:0.2.46-amd64`、`:latest` 均为 `sha256:d52607f238164f34fc9ff5918a6ba1ac5fea752ccf127bf71dd8e0d5b69f855d`；镜像为 Linux/amd64，version/revision 标签匹配发布版本与提交。
- 下载包内二进制为 Go 1.27.5 构建的 Linux/amd64 静态 ELF，嵌入正确的 vcs.revision（`vcs.modified=false`）；SHA-256：`647acf95f22ed4851fc81480dfa4ba1b41d83628d3da46cb0694189c92564f19`。本轮未在隔离环境运行镜像或二进制 `-version`。
- 本版无数据库迁移、无新增配置项。WebSocket 换号尚未用真实账号验证。本轮未更新生产服务器。

## 2026-12-26 WebSocket 路径补齐“模型不支持”换号

- 现象：v0.2.45 只修复了 HTTP 上游；账号启用 Responses WebSocket v2 时，上游以 `error` / `response.failed` 事件返回“模型不支持”，网关仍直接下发给客户端，不换号也不冷却。
- fork 差异：新增 `openai_ws_model_unsupported_failover.go`，由 WSv2 转发、ctx_pool 入站和 WS 透传共用，沿用 HTTP 的判定与 30 分钟账号+模型冷却；仅在当前 turn 未向客户端写出内容时生效。透传模式与 HTTP 透传一致，只处理 ChatGPT 账号的套餐限制。
- 后续 turn 不在网关内重放：仅套餐限制会冷却该账号的模型，并以 1013（`model unavailable on current upstream account; please reconnect`）关闭连接，由客户端重连后重新选号；API Key 账号无此冷却，后续 turn 仍原样返回错误。
- 首轮换号耗尽时，WebSocket 客户端先收到带上游诊断的 400 `error` 事件，再以 1008 关闭，不再只显示 `upstream websocket proxy failed`。
- 同步上游时须保留上述三处接入点。无数据库迁移、无新增配置项。尚未用真实账号验证，已随 v0.2.46 发布。

## 2026-12-24 发版 v0.2.45

- annotated tag `v0.2.45` 指向已推送默认分支的 `dfa3fc62d36017899b2828f4afae39f158361de0`（`fix: 升级 axios、es-toolkit 与 parse5 修复前端安全扫描`），在 v0.2.44 之上包含 Codex 换号与内置客户端版本修复（`c9b040851`）、版本号提交 `2824108ef` 及下方安全升级；版本源为 `0.2.45`。
- 精确发布提交的 [CI](https://github.com/DoodleXu/sub2api/actions/runs/51591046000)、[Security Scan](https://github.com/DoodleXu/sub2api/actions/runs/51591045734) 和 [Release](https://github.com/DoodleXu/sub2api/actions/runs/51592984447) 全部成功；推送 tag 前用 `tools/verify_release_candidate.sh` 与 `tools/verify_release_tag.sh` 核验。
- [GitHub Release](https://github.com/DoodleXu/sub2api/releases/tag/v0.2.45) 于北京时间 2026-12-24 21:22:29 正式发布，非草稿、非预发布，且为仓库 latest，在线更新可直接获取。附件为 `checksums.txt` 和 `sub2api_0.2.45_linux_amd64.tar.gz`；安装包 SHA-256 与校验文件、GitHub asset digest 一致：`16d807777fe8fe1c9674cdd29f0d697b0b85f5a09e0783e86fb4bbd24e12590b`。
- GHCR `ghcr.io/doodlexu/sub2api` 的 `:0.2.45`、`:0.2.45-amd64`、`:latest` 均为 `sha256:7d35bce1b25887ae8d56f7acc07f41458a6140beba629356fd8e5931a1695b9a`；镜像为 Linux/amd64，version/revision 标签匹配发布版本与提交。
- 下载包内二进制为 Go 1.27.5 构建的 Linux/amd64 静态 ELF，嵌入正确的 vcs.revision（`vcs.modified=false`）；SHA-256：`d4335dd83d26ed5665a1d3a869959923cb1dab307117cc67ebb1ebe20b57bc75`。本轮未在隔离环境运行镜像或二进制 `-version`。
- 本版无数据库迁移、无新增配置项。换号修复尚未用真实账号在生产验证。本轮未更新生产服务器。

## 2026-12-24 v0.2.45 发布前安全升级

- v0.2.45 首个候选 `2824108ef` 的 CI 通过，但 Security Scan 被新披露的前端高危漏洞拦下：`axios` GHSA-6746-99mh-37fc（修复版本 1.21.0）、`es-toolkit` GHSA-mc5p-3gj7-h877（修复版本 1.53.1）、`parse5` GHSA-wp8c-jm64-5g84（修复版本 8.1.1）。
- `axios` 依赖升至 `^1.22.0`（锁定 1.23.0）；pnpm override 将 `es-toolkit` 提到 1.53.1 以上（锁定 1.54.0），并只对 `hast-util-from-html`、`hast-util-raw` 使用 `parse5` 8.1.1，测试用 jsdom 仍保留 7.3.0。未新增漏洞豁免，同步上游时须保留这些下限。
- 本地审计例外校验、vue-tsc、ESLint、生产构建与 Vitest 3457 项全部通过。

## 2026-12-24 Codex 直连“此模型不可用”修复

- 现象：Codex 直连 `/v1/responses` 时，若选中的 ChatGPT 账号不支持所选模型，网关直接返回 400，不换号；同一模型经 `/v1/messages` 可正常换号。v0.2.42 起密钥弹窗默认模型改为 `gpt-6.1-sol`，更容易触发。
- 原因：fork 把 `shouldFailoverOpenAIUpstreamResponse` 写成可变参数，Responses、Chat Completions、Alpha Search 与 Live 调用漏传 `account`，“模型不支持”判定因此失效。现恢复为与上游一致的固定签名，`shouldFailoverLiveCreateError` 同步改为固定参数，漏传会直接编译失败。同步上游时不得恢复可变参数写法。
- fork 差异：透传模式（`shouldFailoverOpenAIPassthroughResponseV158`）对 OAuth 账号的“套餐不支持该模型”400 也会换号，并沿用 30 分钟的账号+模型冷却；上游 v0.2.30 仍原样返回。其余 400 保持透传。
- 移植上游 `f280b6833`（已包含在 v0.2.30）：内置 Codex 客户端版本由 `0.146.0` 升至 `0.177.3`，自动同步值低于内置值时使用内置值；管理员手工填写的版本不受此下限约束。fork 尚无 GPT-6.3 描述，版本下限测试只覆盖 6.1/6.2，后续同步时补上。
- 所有账号都不支持该模型时，仍返回上游的 400 诊断信息。无数据库迁移、无新增配置项。

## 2026-12-19 发版 v0.2.44

- annotated tag `v0.2.44` 指向已推送默认分支的 `45a954262db504ee55ea1e066a0854b9d4240327`（`fix: 升级 Go 1.27.5、x/net 与前端 dompurify/vue-i18n 修复安全扫描`），在 v0.2.43 之上包含独立上游成本核算与账面毛利、邀请返利有效期展示（`ff058080c`）、版本号提交 `882575e58`、Actions 恢复后的重触发空提交 `7adacbd1e`，以及下方安全升级；版本源为 `0.2.44`。
- 本仓库 GitHub Actions 自 2026-11-30 后一度不触发任何 workflow（含每周定时 Security Scan），由仓库所有者在 GitHub 侧恢复后，用空提交重新触发检查。
- 精确发布提交的 [CI](https://github.com/DoodleXu/sub2api/actions/runs/50474038326)、[Security Scan](https://github.com/DoodleXu/sub2api/actions/runs/50474038417) 和 [Release](https://github.com/DoodleXu/sub2api/actions/runs/50475388430) 全部成功；推送 tag 前本地用 `tools/verify_release_tag.sh` 核验 annotated tag、发布说明非空、默认分支祖先关系与版本号。
- [GitHub Release](https://github.com/DoodleXu/sub2api/releases/tag/v0.2.44) 于北京时间 2026-12-19 18:24:02 正式发布，非草稿、非预发布，且为仓库 latest，在线更新可直接获取。附件为 `checksums.txt` 和 `sub2api_0.2.44_linux_amd64.tar.gz`；安装包 SHA-256 与校验文件、GitHub asset digest 一致：`0544eb50bc2c1b61990e39e9858d2c47ed2d41a59a43140e13ae1ad1e9dd863b`。
- GHCR `ghcr.io/doodlexu/sub2api` 的 `:0.2.44`、`:0.2.44-amd64`、`:latest` 均为 `sha256:1dd119d080ba47cd494c7ad2a6bb86f41580e4822661784c273cdbf69367827c`；镜像为 Linux/amd64，version/revision 标签匹配发布版本与提交。
- 下载包内二进制为 Go 1.27.5 构建的 Linux/amd64 静态 ELF，嵌入 golang.org/x/net v0.64.0 和正确的 vcs.revision（本次 `vcs.modified=false`）；SHA-256：`4553a84428ee0350f75b7c01a42e9d1b2281edb5b4486c584994e17c376c7232`。本轮未在隔离环境运行镜像或二进制 `-version`。
- 本版包含迁移 250/251（启动自动执行，升级前需备份数据库）；成本采集默认开启且为影子模式，升级后即开始访问 API Key 账号的上游用量接口。真实 New API 来源、跨午夜和断线恢复尚未在生产验收。本轮未更新生产服务器。

## 2026-12-19 v0.2.44 发布前安全升级

- v0.2.44 首个候选 `7adacbd1e` 的 CI 通过，但 Security Scan 被新披露的可达漏洞拦下：Go 标准库 `GO-2026-7037/7038/7039/7049/7051/7052`（修复版本 go1.27.5，其中 7051/7052 同时涉及 `golang.org/x/net`，修复版本 v0.64.0）；前端 `dompurify` GHSA-hrxw-jjj6-2g2j（修复版本 3.5.0）、`vue-i18n` / `@intlify/*` GHSA-9qc3-h48f-7h96（修复版本 11.4.19）。
- 构建基线升级到 Go 1.27.5：`backend/go.mod`、CI（两处）、Release、Security Scan 的版本断言、三个 Dockerfile 及 README/DEV_GUIDE 一起更新；`golang.org/x/net` 升级到 v0.64.0（连带 x/crypto v0.60.0 等 x 系列小版本）。前端 `dompurify` 依赖与 pnpm override 升至 3.5.0，`vue-i18n` 与 `@intlify/message-compiler` 升至 11.4.19。同步上游时必须保留这些安全版本下限，不新增扫描豁免。
- 本地 Go 1.27.5 下 build、vet、govulncheck（0 个可达漏洞）、后端全量 unit 通过；前端 pnpm 9 安装、审计例外校验、vue-tsc 通过，Vitest 3457 项中仅 `OpsOpenAITokenStatsCard` 一项在全量并发下超时失败，单独重跑 3 次均通过，与本次升级无关。

## 2026-12-19 上游成本核算发版前审核

- 审核在途的独立上游成本核算、账号成本展示与邀请返利有效期改动，修复：全局成本设置默认改为影子模式（`shadow=true`），升级后先采集、旧估算仍为主展示，与文档的影子发布步骤一致；账号批量今日统计恢复旧字段 30 秒缓存，新核算在副本上实时附加，避免每次轮询重算；成本“今日”区间改用服务配置时区，与旧版今日统计对齐；影子模式下非 API Key 账号成本不再重复显示，今日统计单元格在影子模式下保留旧口径；倍率探测去除无用变量。
- 已知取舍（未改）：迁移 250/251 编号小于已发布的 252/253，迁移器按文件名逐个记录，生产会正常补执行；`usage_logs` 新触发器对每条日志写一行 `upstream_cost_income`，该表按设计不随日志保留期清理，需关注容量；触发器监听 DELETE 但不处理，后续可在新迁移中移除。

## 2026-12-16 本地 main 拉取与在途改动恢复

- 本地 `main` 从 `ee8b069cc` 快进到 fork `origin/main` 的 `472183c26`（v0.2.43 发布记录），保留远端已完成的官方 v0.2.25 同步及后续修复。
- 原有独立成本核算、账号展示及邀请返利有效期等未提交改动恢复到新基线；成本来源字段随远端拆分接入 `usage_log_repo_insert.go`、`gateway_usage_billing.go` 与 `openai_gateway_usage.go`，保留新增的 30m/12h 缓存写入字段。迁移 250/251 继续作为未提交开发内容保留，本次不执行数据库迁移。
- 成本采集适配器的两处 `ApplyHeaderOverrides` 调用补齐远端新增的 context 参数；Wire 重新生成。验证通过：后端 `go build ./...`、repository/service/server/upstreamcost 相关 751 项测试；前端类型检查、成本/账号/邀请页 95 项测试、i18n 3 项测试和生产构建；未执行真实数据库集成测试。
- 拉取前完整工作区（含未跟踪文件）保存在 `临时保护：pull 前工作区改动 2026-12-16` stash，恢复后继续保留备份；本次不创建提交、不推送、不部署。

## 2026-11-29 发版 v0.2.43

- annotated tag `v0.2.43` 指向已推送默认分支的 `949dc9a406b81495acd104bf6966fd726acd5256`（`chore: 准备发布 v0.2.43`），在 v0.2.42 之上包含 PR #6（复合分组异步生图，合并提交 `637dc440d`）和 PR #5（创作台接入 GPT Image 2.5/2.6、GIF/SVG 与标注层编辑、会话与提交缺陷修复、自定义端点 API Key 外发提示，合并提交 `8f25dc8fa`）；版本源为 `0.2.43`。
- 精确发布提交的 [CI](https://github.com/DoodleXu/sub2api/actions/runs/46252048359)、[Security Scan](https://github.com/DoodleXu/sub2api/actions/runs/46252048373) 和 [Release](https://github.com/DoodleXu/sub2api/actions/runs/46253079410) 全部成功；推送 tag 前本地用 `tools/verify_release_tag.sh` 核验 annotated tag、发布说明非空、默认分支祖先关系与版本号，并手工确认两项检查成功；`tools/verify_release_candidate.sh` 在推送后补跑，结果通过。
- [GitHub Release](https://github.com/DoodleXu/sub2api/releases/tag/v0.2.43) 于北京时间 2026-11-29 18:40:32 正式发布，非草稿、非预发布，且为仓库 latest，在线更新可直接获取。附件为 `checksums.txt` 和 `sub2api_0.2.43_linux_amd64.tar.gz`；安装包 SHA-256 与校验文件、GitHub asset digest 一致：`4ffa0a86fb8975f9f1c6d08bf16d99a79791d13f5c3a47db898469cd19ca587c`。
- GHCR `ghcr.io/doodlexu/sub2api` 的 `:0.2.43`、`:0.2.43-amd64`、`:latest` 均核对为 `sha256:213475bddd52dae013bb7920cfcc26438ec5012bb1c94ba80f44ccf635dfffbf`；实际镜像为 Linux/amd64，version/revision 标签匹配发布版本与提交。
- 下载包内二进制为 Go 1.27.4 构建的 Linux/amd64 静态 ELF，嵌入 brotli v1.2.7、klauspost/compress v1.20.2 和正确的 vcs.revision（`vcs.modified=true` 来自发布流程把前端产物放入 `backend/internal/web/dist/` 后再编译，与 v0.2.42 一致）；SHA-256 与镜像 `/app/sub2api` 一致：`219e147d6af76b68449c4fcb54ae00ef0bfac088cc265a0511964cf3fa21f89d`。隔离网络中经正常 entrypoint 运行 `-version`，报告 0.2.43 和正确提交；`pg_dump --version` / `psql --version` 均正常，为 PostgreSQL 18.7。
- 本版无数据库迁移、无新增配置项。已有显式模型映射或分组白名单的需主动加入 2.5/2.6 模型。创作台新功能（含 GIF/SVG/markup 与复合分组 Key 生图）尚未在浏览器或真实上游中实测。本轮未更新生产服务器。

## 2026-11-27 发版 v0.2.42

- annotated tag `v0.2.42` 指向已推送默认分支的 `a94ca7764f2fce6b7a18ee64a4ebc3c447fb98ca`，包含下方官方 v0.2.25 同步（PR #3，合并提交 `4e78f1417`）、合并后的 CI 修复（分组日汇总持久化时区迁移 253、账号成本测试口径、创作台蒙版用例竞态）；版本源为 `0.2.42`。
- 精确发布提交的 [CI](https://github.com/DoodleXu/sub2api/actions/runs/45934687734)、[Security Scan](https://github.com/DoodleXu/sub2api/actions/runs/45934687727) 和 [Release](https://github.com/DoodleXu/sub2api/actions/runs/45951904437) 全部成功；`tools/verify_release_candidate.sh` 核验默认分支祖先关系、版本号和两项检查后，才创建并推送 annotated tag。
- [GitHub Release](https://github.com/DoodleXu/sub2api/releases/tag/v0.2.42) 于北京时间 2026-11-27 14:31:01 正式发布，非草稿、非预发布，且为仓库 latest，在线更新可直接获取。附件为 `checksums.txt` 和 `sub2api_0.2.42_linux_amd64.tar.gz`；安装包 SHA-256 与校验文件、GitHub asset digest 一致：`abe5f79af9e6bf4af6c3d845eb6b4820b40ba62f7038808c02fff42dd1322fe5`。
- GHCR `ghcr.io/doodlexu/sub2api` 的 `:0.2.42`、`:0.2.42-amd64`、`:latest` 均核对为 `sha256:d62f8e61234c619c84d1f74ec9d6aac53d26bc7385c6fcd79fb3f7d7f9816dba`；实际镜像为 Linux/amd64，version/revision 标签匹配发布版本与提交。
- 下载包内二进制为 Go 1.27.4 构建的 Linux/amd64 静态 ELF，嵌入 brotli v1.2.7、klauspost/compress v1.20.2 和正确的 vcs.revision；SHA-256 与镜像 `/app/sub2api` 一致：`f49d2bc9c0ef2860c545cae29cb68e83ed3472fb416d1ae4420df53923ac5296`。隔离网络中经正常 entrypoint 运行 `-version`，报告 0.2.42 和正确提交；`pg_dump --version` / `psql --version` 均正常，为 PostgreSQL 18.7。
- 升级首次启动会自动执行迁移 249–253。本轮未更新生产服务器。

## 2026-11-25 合并上游 v0.2.25

本节是当前行为规范；取代下方历史章节中“上游拆分文件保持删除、增量迁入 fork 聚合文件”的要求。

- 从 fork `1b6300d2d`（v0.2.41 发布记录）在分支 `sync/upstream-v0.2.25` 合并官方最新正式 release `v0.2.25`（`348997267d756eab5729bb6b78a275a15d18796a`，GitHub 发布于 2026-11-24）；完整上游基线由 v0.2.19 升至 v0.2.25，未越过 release 合并 upstream/main。版本源保持 fork 的 `0.2.41`。本地陈旧的 `main`（仍停在 v0.2.15 合并）未使用。
- 预检共 113 个冲突路径（92 个内容冲突、21 个 modify/delete）。
- **文件布局回归官方**：21 个上游拆分文件（`admin_account/group/user.go`、`gateway_{anthropic_passthrough,bedrock,claude_oauth_body,count_tokens,forward,upstream_request,upstream_response,usage_billing}.go`、`openai_gateway_{forward,passthrough,request_body,usage}.go`、`setting_public.go`、`repository/usage_log_repo_{insert,query,stats,trend}.go`、`handler/admin/setting_handler_update.go`），以及 fork 曾掏空的 `openai_gateway_response_handling.go`、`openai_gateway_upstream_errors.go`，全部按上游文件重建：逐个顶层声明对 fork 副本、v0.2.19 基线和 v0.2.25 做三方合并后写回官方文件，并从 fork 聚合文件（`gateway_service.go`、`openai_gateway_service.go`、`admin_service.go`、`setting_service.go`、`usage_log_repo.go`、`setting_handler.go`）及 `*_v158.go`、`*_bridge.go` 等扩展文件删除原副本。由此清空的 `admin_account_duplicate.go`、`gateway_cache_storage_billing.go`、`openai_ws_compat_fork_bridge.go`、`openai_fast_service_tier_compat.go`、`openai_request_body_compat.go`、`openai_stream_account_sideeffects_bridge.go`、`openai_gateway_passthrough_v158.go`、`openai_passthrough_failover_bridge.go` 已删除。后续同步上游时，主流程以官方文件为准，fork 扩展只放在独立文件或官方文件内的明确分支，不再把上游拆分文件折回聚合文件。
- `Forward` 保留 fork 的账号质量/欠费出站包装，原 `gateway_service.go` 中的 `forwardQualityCore` 迁入 `gateway_forward.go`，与上游 `Forward` 主体做三方合并（Claude 5.5 校验、Anthropic speed=fast 计费层、Web Search 模拟、旋转 token 重试等全部合入）。`ForwardImages` / `forwardImagesQualityCore` 同样保留包装。
- 管理端：`NewAdminService` 改用上游签名（首参 `cfg`、`channelCacheInvalidator`、`userPlatformQuotaRepo`），删除 fork 无用的 `_ DashboardCostSnapshotRefresher` 占位参数。账号复制继续丢弃探测开关、费率同步和探测快照（另加上游的分组同步开关）；账号更新改用上游 `AccountBillingSettingsUpdate`，`AccountBillingSettingsArchiveRepository` 同步改为接收该结构，保持归档与计费设置同事务提交。非 OpenAI 分组同时清除新增的 `ForceOpenAIUltrafast`。
- 上游计费探测重构为 `fetchBilling` 后，fork 的 New API 使用日志回退只在上游真实返回 404/405 时触发（新增 `errBillingEndpointNotFound`，仍视为 unsupported，官方域直接跳过的路径不回退）；`/v1/usage` 实际花费补充探测复用 `fetchBilling` 解析出的地址、密钥、代理与 TLS 画像。
- Anthropic 兼容用量：采用上游 `normalizeAnthropicCompatiblePromptUsage`（含 Kimi message_start/delta 语义修复与显式 cache_read 优先），删除 fork 功能重叠的 `normalizeCNProviderUsageAliases`。
- Cyber 会话屏蔽：采用上游按已屏蔽前缀长度精确匹配 transcript 的修复（#8519，长会话不再因 256 项截断被误拦），`CyberSessionBlockStore`/`CyberSessionBlock` 用上游结构；保留 fork 的旧单 key 存储回退、写入结果 bool 返回、`CyberSessionBlockKeyWithFallback`（Alpha Search `body.id`）与 `FindCyberSessionBlockedKey`，新增 `MarkCyberSessionBlockedKey`。顺带修复 fork 旧回退把 `[]string` 传给 `firstNonEmptyString(...any)` 导致永远写入空 key 的缺陷。
- Alpha Search 保留 fork 简化的 failover/运维记录结构，接入上游账号副作用判定：401/404/405 与非账号状态类 403（如“Literature search is unavailable.”）只换号、不写账号错误，避免一条请求逐号停掉整个号池。
- 生图：保留 fork 的真实图片校验、8 张参考图、单件/总量上限，上游新增的 `markup` 上传同样走校验、只允许一次并计入总量；上游 Codex 直连 JSON 回退（stream=true 仍返回整图时转成完成事件，避免已计费图片被丢弃或换号重试）替代 fork 原先的直接忽略，并保留首图 TTFT 统计；保留 Agent Identity 脱敏，接入 `requiresCodexDirectImages`。
- 生图意图识别采用上游字节预检与单次根遍历结构，但继续不把 Responses Lite `input[].additional_tools` 里的 `image_gen` 视为生图意图（见 2026-07-12 规则）。
- OpenAI 调度：保留 fork 的布尔资格判断、利润门、代理隔离观测与 Guardian 父账号粘性；移植上游 1K/2K/4K 生图尺寸分档（`selectAccountWithSchedulerBySize`、尺寸否决与溢出绑定）以及“分组隐私要求复用认证快照”。快照服务采用上游“冷却账号保留在快照成员中、读取时再判时间类阻断”的修复（候选查询仍排除归档账号与失效母账号），保留 fork 的设置服务注入与全量重建请求通道。网关调度阈值过滤改用上游原地压缩实现（两个调用方传入的都是独占的新切片）。
- `previous_response_id` 亲和：高级调度的续链分支改用上游完整资格判断（分组归属、隐私、运行时阻断、渠道限制、能力、生图尺寸否决、fork 利润门、代理隔离），不再只查隐私与传输；legacy 调度去掉 fork 早期“仅 `previousResponseCanMove` 时才走续链层”的门控（无记录原因，与高级调度语义相反），并补上尺寸否决与分组归属检查。上游 `applyLegacySelectionDecision` 依赖 fork 没有的 `stickySessionHit` 字段，未移植。
- Antigravity：上游“一个请求的无原因 429 最多冷却一个账号”的规则同时接入 fork 的 smart retry 冷却点（fork 该路径原先直接冷却，会让同一个超大请求逐号冷却整个号池）。
- 账号用量：只有真正拿到额度观测的探测才标记 `active`；探测失败或返回空额度时保持 `passive` 并给出 `quota_refresh_failed`，不再因“尝试过探测”就当作新鲜读取。
- 支付：EasyPay 在格式正确的响应中明确拒绝退款时返回 `payment.RefundRejectedError`，服务层据此按“已确定失败”处理（原子回补扣减、订单记为 `REFUND_FAILED` 并写 `REFUND_GATEWAY_FAILED` 审计），不再当作结果未知挂起；网络错误、非 JSON、HTTP 错误仍按未知处理，继续走 fork 的未知提交保护。
- OAuth 刷新：OpenAI OAuth 刷新改走上游 CAS 持久化后，fork 的账号质量授权（只放行发起刷新的请求、并发的管理员恢复/替换/暂停仍拦截）移到 CAS 成功分支执行。
- 用户请求推理强度：恢复 fork 在早期合并中丢失的 `stampOpenAIRequestedReasoningEffort`（Responses / Messages 两处用量提交），使上游按轮次 `configuration_update` 记录的推理强度真正写入用量日志。
- Service tier（**待业务确认**）：转发结果继续沿用 fork 规则“上游回报的档位优先”（第 347 行记录的计费口径，宁可漏收不多收），并叠加上游计费阶段的降档解析与降档审计日志。上游的规则是转发结果保留请求档位、只在计费阶段按回报降档，且把 Codex OAuth 私有后端回报的 `default` 视为不可信（实际为 Fast 时仍按 priority 计费）。两条上游测试已按 fork 规则调整。若希望 Codex OAuth 的 Fast 请求按 priority 计费，需要改回上游规则并同步约 8 个 fork 测试。
- 测试适配：上游新测试中上传的假图片字节改为真实 1×1 PNG（fork 校验真实图片）；按 fork 的 `TestMain` 规则移除测试文件里的 `gin.SetMode`；SSE 单行默认上限断言改为 128MB；计费探测分组同步测试按 fork 的 `/v1/usage` 第二次请求调整；原生 WS 后续轮次在上游断线时 fork 不做同号重连，握手 429 用例改为断言直接关闭且不重放首帧。
- OpenAI Responses 主链路（`openai_gateway_{forward,passthrough,request_body,usage,response_handling}.go`）：`Forward` 同样保留 fork 包装，`forwardQualityCore` 迁入 `openai_gateway_forward.go`。fork 的裸 `error` 状态机（单个 `response.failed`、保留用量、已输出不重放、cyber_policy）、欠费 `BalanceFailover` 门、Agent Identity 刷新与脱敏、OpenCode UA 继续保留；接入上游 codex 账号身份命名空间（请求体与透传请求头）、`openAIGroupForcedServiceTier`（分组强制 Fast 覆盖客户端显式档位、Ultrafast、缺省档位的 `force_priority`）、OAuth 透传在客户端 `stream=false` 时把 SSE 聚合为 JSON（#7978）、keepalive 直通、非 completed 终态回退、指令回显还原、`invalid_encrypted_content`/上下文窗口错误的结构化错误体，以及容量削减与 OpenAI 空闲 failover。`handleErrorResponsePassthroughV158`、`handleFailoverErrorResponsePassthroughV158` 等 V158 副本并回上游函数名，`handleNonStreamingResponsePassthrough` / `handlePassthroughSSEToJSON` 恢复上游显式签名。
- 已知差异：WebSocket 透传首 token 时间跟随上游 `openai_ttft_mode` 设置（默认 semantic），HTTP SSE 路径仍用 fork 的可见输出口径；`ClearActualOpenAIUpstreamEndpoint`、`filterOpenAIResponsesNoneReasoningEffortForAccount`、`setCodexToolNameReverse` 在 fork 的 `Forward` 中早已缺席，本轮未恢复（fork 使用自己的客户端工具名还原）。
- 流式失败：Chat Completions / Messages 兼容路径在非 failover 失败终态前补上上游的账号侧副作用处理；Messages 路径接入上游 held 输出缓冲，没有缓冲内容时仍走 fork 的兼容错误写出，读错误先释放缓冲再返回脱敏错误。
- 配额与用量：OpenAI 额度头部构建保留 fork 失败即拒绝（重读账号、拒绝归档/无法解析的影子账号），叠加上游受限管理员 key 的账号范围校验；受限 key 读取额度只调额度 API。用量窗口统计采用上游实现并补 nil 防护。
- 配置：保留 fork 的非流式响应体与 SSE 单行默认上限 `128MB`（上游为 8MB / 500MiB），采纳上游 SSE 队列/事件预算、请求体内存预算、读写超时、MCP OAuth 与 OpenAI 传输错误冷却开关。CI / Security Scan / Release 的 Node 跟随上游升到 24，Go 校验 1.27.4。
- 前端：保留 vue-i18n / message-compiler 11.4.17 安全版本、`onlyBuiltDependencies`、`engines.node >=22`，不恢复无引用的 `xlsx`；锁文件需用 pnpm 9 维护（与 CI 一致）。`GroupsView` 上游新增的 Ultra Fast 开关改用 fork 的内联开关按钮（fork 已移除 `Toggle` 组件）；账号用量刷新中 OpenAI OAuth 保留更新后立即刷新，其他平台用上游可见时加载；`AccountsView` 全局探测开关复用 fork 设置对象。
- 新增迁移 `249_add_usage_logs_api_key_cost_index_notx.sql`、`249_mcp_oauth.sql`、`250_openai_cache_write_ttl.sql`、`251_group_force_openai_ultrafast.sql`、`251_group_usage_rollup_nonblocking_build.sql`、`252_channel_pricing_ultrafast_multiplier.sql`，与 fork 同号迁移按完整文件名并存，历史文件不改名。
- 分组日汇总时区：上游 251 以会话时区重建了 usage_logs 失效触发器函数，覆盖了 fork 227「按持久化 `timezone_name` 计算日期」的修复。新增 fork 迁移 `253_group_usage_rollup_persisted_timezone.sql`，保留 251 的非阻塞重建语义（`expired_before`、`building_until`、`build_dirty_from`、`FOR KEY SHARE`），只把时区来源恢复为状态行的 `timezone_name`；不修改上游 251 文件。
- 账号成本口径：继续沿用 fork `50ae39476` 规则，`account_cost` 为 `account_stats_cost`（历史行回退 `total_cost`），不再乘 `account_rate_multiplier`；上游新增的按模型统计集成测试已按此调整。
- 验证（本地 Go 1.27.4）：后端 `go build ./...`、`gofmt`、`go vet -tags unit ./...` 与 `go vet -tags integration ./...` 通过；`TZ=UTC go test -tags=unit -count=1 ./...` 全量 60 个包通过；golangci-lint v2.14.0 为 0 issues；Wire 与 Ent 已重新生成。前端 `pnpm install --frozen-lockfile`、`vue-tsc --noEmit`、全量 ESLint、生产构建通过，Vitest 415 个文件 3413 项全部通过。真实 PostgreSQL / Redis 集成测试（`TZ=UTC go test -tags=integration ./...`，含 249–253 迁移）54 个包全部通过。本轮仅同步源码，未推送、未发版、未部署。

## 2026-11-17 发版 v0.2.41

- annotated tag `v0.2.41` 指向已推送默认分支的 `fd5c8edf728f75af6cdbb7c324755dba7bdbeeb2`，内容为 usage_logs 批量写入列对齐修复（#1）和 Go 1.27.4 / brotli v1.2.7 / klauspost/compress v1.20.2 安全升级（#2），详见文末 2026-11-17 两节；版本源为 `0.2.41`。无数据库迁移和配置变更。
- 首个版本提交 `0ddceb705` 的 Security Scan 因三个新增可达漏洞（GO-2026-6859/6888/6865）失败，所以没有在该提交上打标签；由 #2 修复后，改在合并提交上发布。
- 精确发布提交的 [CI](https://github.com/DoodleXu/sub2api/actions/runs/44054368827)、[Security Scan](https://github.com/DoodleXu/sub2api/actions/runs/44054368706) 和 [Release](https://github.com/DoodleXu/sub2api/actions/runs/44056000528) 全部成功；`tools/verify_release_candidate.sh` 核验默认分支祖先关系、版本号和两项检查后，才创建并推送 annotated tag。
- [GitHub Release](https://github.com/DoodleXu/sub2api/releases/tag/v0.2.41) 于北京时间 2026-11-17 17:34:11 正式发布，非草稿、非预发布。附件为 `checksums.txt` 和 `sub2api_0.2.41_linux_amd64.tar.gz`；安装包 SHA-256 与校验文件、GitHub asset digest 一致：`3fb073722e8492a5952e381854dd1b9b713ad296193a2987b6a612ff2b1ee689`。
- GHCR `ghcr.io/doodlexu/sub2api` 的 `:0.2.41`、`:0.2.41-amd64`、`:latest` 均核对为 `sha256:012f8cf9a26af0abdb74a2fafbead6117ace96402de6ed11772bb6e369127681`；实际镜像为 Linux/amd64，version/revision 标签匹配发布版本与提交。
- 下载包内二进制为 Go 1.27.4 构建的 Linux/amd64 静态 ELF，嵌入 brotli v1.2.7、klauspost/compress v1.20.2 和正确的 vcs.revision；SHA-256 与镜像 `/app/sub2api` 一致：`b5764f8af15cca62ca4db8a6524336ba515fdd5401c149e2f27bbf9020d68343`。隔离网络中经正常 entrypoint 运行 `-version`，报告 0.2.41 和正确提交；`pg_dump --version` / `psql --version` 均正常，为 PostgreSQL 18.7。
- 本地在 Go 1.27.4 下通过后端全量 unit（58 个包）、真实 PostgreSQL / Redis integration（51 个包）、build、vet、gofmt、govulncheck；golangci-lint 由 CI 验证。本轮未更新生产服务器。

## 2026-11-02 发版 v0.2.40

- annotated tag `v0.2.40` 指向已推送默认分支的 `e3d5f1a191196c0661c46737a04e09c182351031`，包含官方 v0.2.19 同步及下方审核修复；版本源为 `0.2.40`。
- 精确发布提交的 [CI](https://github.com/DoodleXu/sub2api/actions/runs/41436932448)、[Security Scan](https://github.com/DoodleXu/sub2api/actions/runs/41436932226) 和 [Release](https://github.com/DoodleXu/sub2api/actions/runs/41438611001) 全部成功。默认分支祖先关系、已提交版本号和两项成功检查核验通过后才创建并推送 annotated tag，发布流程再次核对标签未移动。
- [GitHub Release](https://github.com/DoodleXu/sub2api/releases/tag/v0.2.40) 于北京时间 2026-11-02 19:45:09 正式发布，非草稿、非预发布。附件为 `checksums.txt` 和 `sub2api_0.2.40_linux_amd64.tar.gz`；安装包 SHA-256 与校验文件、GitHub asset digest 一致：`8d1ffcebcf8e9ef5a72aed55fe9bf9b3e5f1a4ed8a3a33cd14eb041e9a7cde5d`。
- GHCR `ghcr.io/doodlexu/sub2api` 的 `:0.2.40`、`:0.2.40-amd64`、`:latest` 均核对为 `sha256:990a71d435caf5c80b12e847ac231e1041b93ae4b28e71f1eb374330bc560127`；实际镜像为 Linux/amd64，version/revision 标签匹配发布版本与提交。
- 下载包内二进制确认为 Go 1.27.3 构建的 Linux/amd64 ELF，SHA-256 与镜像 `/app/sub2api` 一致：`600eeff5aadd93c336e0ffba4d5a5ba9699f2e8471cca75e2770bc7df9c62cab`。隔离网络中经正常 entrypoint 运行 `-version` 报告 0.2.40 和正确提交；`pg_dump --version` / `psql --version` 均正常，为 PostgreSQL 18.6。
- 审核修复后的本地后端全量 unit/integration、vet、构建、golangci-lint（0 issues），前端 402 个文件 3201 项测试、类型检查、ESLint、生产构建，以及 7 项 Shell / 10 项发布辅助检查通过。govulncheck 无可达漏洞；前端生产依赖 high/critical 均为 0，仍有既有 KaTeX low 告警，安全豁免清单保持为空。
- 发布说明明确迁移 246 会开启历史 Gemini/Antigravity 分组生图权限，升级后需按业务要求复核；图片按张计费默认关闭。主工作区原有 38 个已跟踪文件改动、21 个未跟踪文件全部恢复并逐文件核对；独立成本核算 250/251 未纳入发布。恢复后的前后端构建、类型检查和成本展示 68 项测试通过。本轮未更新生产服务器。

## 2026-11-02：v0.2.40 发布审核

- 发布范围为上游 v0.2.19 同步提交 `8cbe94b68` 和本节修复；独立成本核算 250/251 及主工作区其他未提交改动继续单独保留，不纳入发布。
- P1 流式终态：OpenAI OAuth 透传在已输出内容后收到裸 `error`，若随后只有 `[DONE]`、EOF 或读错误，原实现可能返回成功并漏掉失败终态。审核建议让原生和透传共用失败帧格式，统一保留真实用量、账号侧处理及审计。现已修复为单个 `response.failed`，已输出内容不重放；若后续收到正式 `response.completed` / `response.failed`，仍以正式终态及其用量为准。已收到失败终态和 `[DONE]` 时不再等待上游关闭连接。
- P1 欠费与风控：补齐裸错误最终失败时的明确欠费停调，并让原生/透传的裸 `cyber_policy` 保留上游已消耗 token；风控拒绝继续不触发账号欠费停调。覆盖了输出前后、EOF、异常读取、正式终态恢复和连接延迟关闭的回归。
- 安全依赖：生产依赖审计确认 Vue I18n 9.14.5 的 `srcdoc` XSS 无受支持补丁，升级 Vue I18n / message compiler 至 11.4.17；同时更新 follow-redirects 至 1.16.2、decode-uri-component 至 0.5.1。CI、Security Scan、Release 的 Node 版本统一为 22，开发文档与前端 engines 同步；Docker 构建继续使用满足要求的 Node 24。套餐卡测试改为断言实际翻译文案，不再依赖旧运行时缺少编译器时的 key 回退。
- 本轮没有删除业务 API 或旧客户端字段；保留既有管理员密钥兼容、付款/退款、归档、签到、运营中心和生图管理边界。版本源更新为 `0.2.40`，发布继续限定 Linux/amd64 二进制和 GHCR 镜像。
- 本地检查、精确 SHA 的 CI/Security Scan、发布流程及产物核验均已通过，证据见上方发布记录。本轮不部署生产服务器。

## 2026-11-02 合并上游 v0.2.19

- 从 fork `be37caca31f17ae8d288010dc131864573809cb7`（v0.2.39 发布记录）合并官方最新正式 release `v0.2.19`，提交为 `dece26153621959ccd7635814f4b2d08304e681a`，GitHub 发布于北京时间 2026-10-28 18:16。完整上游基线从 v0.2.16 升至 v0.2.19；未合入 release 之后的 upstream/main。版本源继续保持 fork 的 `0.2.39`。
- 新增按动作、分组、平台和账号类型授权的管理员 API Key（摘要存储、到期/IP 限制、撤销审计）、OpenAI/Composite 专用图片端点按实际出图张数计费（默认关闭），以及 GPT-6.1 Terra、Grok 模型目录诊断、Gemini 显式缓存绑定重试和共享容量/工具签名恢复等官方增量。
- 保留签到、运营中心、OAuth 人民币成本和 API Key 利润、归档及影子账号生命周期、Web 创作台、生图历史/批处理、邮件群发、支付订阅升级、Agent Identity 脱敏、Responses Lite、欠费停调、调度利润门和同号重试预算。非 OpenAI 分组的 Codex manifest 继续返回合法空目录，避免覆盖客户端内置模型元数据；新目录回归按此 fork 契约适配。
- Antigravity 保持公共有界同号重试与独立付费积分许可，不重新启用上游单账号原地长重试、限流绕过或其专属延迟探针；非 Antigravity 请求不额外扫描 Antigravity 账号桶的回归继续保留。
- 68 个冲突路径逐项处理；上游已拆分而 fork 仍聚合的模块按实际函数归属接入增量，通用/OpenAI 调度沿用官方文件布局。保留 Go 1.27.3、安全依赖版本下限及 `linux/amd64 + GHCR` 发布链路，补入上游更新的 Go 依赖和前端安全覆盖；账号筛选折叠与对应中英文文案继续保留。
- 图片按张开关只影响专用图片端点，混合 Responses/Chat/WS 请求仍保留 token 计费。multipart 图片单文件上限跟随官方放宽至 50 MiB，继续拒绝超限而不截断，并保留 fork 的真实图片校验、尺寸/像素、8 张参考图与 80 MiB 总量限制。图片下载继续使用 fork 的 HTTPS、公网 IP 固定、防重定向泄密和文件魔数校验，不恢复环境代理绕过这些限制的路径。
- 支付继续使用 fork 的退款尝试标识、扣减谱系、原子审计/补偿和未知提交保护；合入官方 pending 退款保留扣减的修复，确认成功不二次扣减、失败按原金额原子补偿，补偿不可用时保留 pending 禁止再次发起退款。补入余额缓存失效、支付宝终态查询及按持久化尝试恢复，EasyPay 通知继续经供应商订单查询确认。
- API 兼容：保留原有业务路径与 fork 字段；OpenAI `/v1/models` 在旧目录字段基础上补全标准 `object/created/owned_by`。既存全权管理员 key 继续使用和轮换，密钥管理仅接受 JWT；按上游安全设计停止首次创建旧版全权 key，新建使用受限 key。受限 key 对未登记的 fork 路由默认拒绝；JWT 管理员和既存 key 的其他权限语义保留。
- 新增迁移 `246_enable_gemini_image_generation_groups.sql`、`247_scoped_admin_api_keys.sql`、`248_group_image_count_billing.sql`；与 fork 既有 246/247/248 同号不同名，执行器继续按完整文件名识别，历史文件不改名、不改校验。原主工作区尚未提交的独立成本核算 250/251 及其他改动不纳入本次同步提交。
- 验证通过：后端全量 unit（含独立 PostgreSQL 的受限密钥生命周期、并发轮换、范围分页、导入身份与归档/影子父账号过滤），全量 integration（真实 PostgreSQL 18.1 / Redis 8.4，执行全部迁移），unit-tag vet、普通构建、Linux/amd64 嵌入前端构建及隔离容器 `-version` 启动；golangci-lint v2.14.0 为 0 issues。前端 402 个文件、3201 项测试，类型检查、ESLint、生产构建和 7 项部署/发布 Shell 检查均通过。既有进程级内存断言曾出现一次波动，原 8 MiB 阈值未改动，独立连续 3 次与最终全量复跑通过。本轮仅同步源码，不执行版本发布或生产部署。


## 2026-10-24 发版 v0.2.39

- annotated tag `v0.2.39` 指向已推送主线的 `828a7ef49878c5160c4db47afe865a282d0b64a8`，版本源为 `0.2.39`，包含下方调度收敛、官方修复定向回迁、备份修复及终审补修；完整上游基线仍为 v0.2.16，并非整仓同步官方 v0.2.18。
- 精确发布提交的 [CI](https://github.com/DoodleXu/sub2api/actions/runs/40103073627)（后端全量 unit、真实 PostgreSQL/Redis integration、前端全量3054项测试及类型/lint、Shell 与发布辅助检查）、[Security Scan](https://github.com/DoodleXu/sub2api/actions/runs/40103073640) 和 [Release](https://github.com/DoodleXu/sub2api/actions/runs/40103913854) 全部成功。候选核验脚本通过后才创建并推送带中文发布说明的 annotated tag。
- [GitHub Release](https://github.com/DoodleXu/sub2api/releases/tag/v0.2.39) 于北京时间 2026-10-24 22:50:32 正式发布，非草稿、非预发布。附件为 `checksums.txt` 与 `sub2api_0.2.39_linux_amd64.tar.gz`；安装包 SHA-256 与校验文件及 GitHub asset digest 一致：`f20318cef424a048e0781e8cdab379de2bcef6fd73756ee189a8093c2baa6b53`。
- GHCR `ghcr.io/doodlexu/sub2api` 的 `:0.2.39`、`:0.2.39-amd64`、`:latest` 均核对为 `sha256:d47990c8a556fe85b347e312ef5b63293117b62b7147b840b7aa89da5711a0b3`；平台为 Linux amd64，镜像版本与 revision 标签匹配发布提交。
- 下载包中的 Linux/amd64 ELF 二进制使用 Go 1.27.3 构建，构建信息包含正确提交；其 SHA-256 与实际拉取镜像的 `/app/sub2api` 一致：`527b71d55bf64a20f71ea10c6520459fa443a48b7ee719d98b3ef26965621c48`。隔离网络运行镜像的 `-version` 报告正确版本和提交，`pg_dump --version` / `psql --version` 均正常（PostgreSQL 18.6）。
- 本地7项 Shell/发布核验测试及嵌入前端的构建通过。无新增数据库迁移、列删除或业务 API 路径删除；旧健康排序开关保持输入兼容但读出固定停用，独立欠费停调和迁移249保护继续保留。
- 本轮完成 GitHub/GHCR 发版，未更新生产服务器；上线仍按 `docs/ACCOUNT_QUALITY_SCHEDULING_CN.md` 验证迁移回滚、小流量性能与安全边界。

## 2026-10-24：调度收敛、官方修复回迁与扩展边界

本节是当前行为规范；取代下方历史章节中“默认启用健康优先”“普通故障禁止同账号重试”及“上游拆分文件必须保持删除”的要求。开发基线为 fork `ba248cced`（v0.2.38），开发分支 `codex/fork-convergence`，按授权终审后合入 fork `main` 并推送、清理已合并分支；本轮不修改版本号，不创建发布、不部署。

- 选号恢复官方的优先级、负载、粘性/逃逸、Top-K 与配置权重；删除 fork 的全量健康样本排序、Redis 健康历史/CAS、共享探测租约及新冷桶单并发限制，恢复原有 OpenAI 健康熔断入口。旧 `account_quality_scheduling_enabled` API 字段继续接受，读出固定 `false`、保存归一为 `false`，其余设置正常保存。账号 `quality_scheduling` 保留兼容结构和欠费暂停说明，`strategy=legacy`；不再收集/展示旧分桶质量样本。旧统计键按原 TTL 自然过期，不删除财务阻断键。
- 保留明确欠费自动停调、备注幂等、管理员恢复、调度代际、影子母账号归属、请求级 OAuth 刷新授权以及迁移249的暂停所有权保护。安全校验使用 `GetAccountDispatchState` 单条投影查询，避免加载分组和代理关联；适配器入口与真正出站前的检查均保留，防止检查间管理员操作被绕过。没有把数据库/Redis 不可用改成任意放行。
- 恢复适配器明确允许且尚无有效输出的有界同号重试，遵守账号次数、错误级上限、取消、截止时间和 Retry-After。明确欠费、凭据失效、401/403、已输出内容或不能安全重放的请求不走公共同号重试。耗尽/硬失败/利润否决账号仍保留在本轮排除集中，不通过清空候选池进行无限重试。WS 按安全重建的当前轮处理，成功进入下一轮后才重置轮内预算。
- 终审修复调度设置保存未更新实际缓存的问题：按仓库发布设置快照，旧在途读取通过 CAS/LoadOrStore 防止覆盖新值，策略变更通知使用实际旧快照；保存立即生效、并发读取、仓库隔离和快照不可变回归及 race 通过。上游长 Retry-After（含毫秒和流内提示）保持原最短等待语义，超过8秒预算时换号，不提前重试。
- Gemini Vertex 共享容量429采用官方分类与原有有界服务内恢复；Antigravity 的明确模型容量503交给公共最多3次重试预算，不恢复嵌套的60次容量重试循环；显式免费额度转付费积分仍有单次许可，不能绕过欠费保护。
- 定向回迁官方 `89654873f`（模型映射签名）、`38b72d734`（限流写时复制）、`53002f677`（调度快照解码复用）、`67dca9687`（配额按窗口更新）的相关实现和回归测试。配额类型资格仍保持现有 API Key/Bedrock 范围，没有顺带开启 Vertex 配额新功能；账号已删除时跳过其配额计数，但继续用户/订阅等其余合法结算。
- 定向回迁 `89ad4c2ca`（Vertex 共享容量）、`e068c3d02` 和 `c591412c4`（queued/metadata/空输出安全恢复、Codex CLI 身份、重试提示）。只按当前模块实际执行路径移植，没有宣称整仓已同步 v0.2.18。剩余官方支付、其他提供商功能等增量留给正常版本同步，避免与本轮修复捆绑。
- 备份以官方 v0.2.18 实现为基准恢复月度归档 UI、份数/日期/永久保留口径、独立删除确认、备份唯一对象名、恢复状态写回与多实例记录锁，以及继承 S3 密钥后的重新加密。保留 fork 的读取失败保护、S3 配置更新通知图片存储失效和生命周期配置。核心账号/代理导入导出移入 `BackupCoreDataImport.vue`，官方备份页仅挂载该组件。
- 将原聚合文件中的66个通用调度声明和60个 OpenAI 调度声明原样迁回 `gateway_scheduling.go`、`openai_gateway_scheduling.go`。归档过滤、利润门、影子账号与模型能力边界保留。后续以官方模块布局承载主流程、独立文件/组件承载 fork 扩展；不新建通用插件框架，不要求为了保留业务而继续维护万行聚合文件。
- 删除全仓无调用的 Gemini 旧边际计费入口及其选项，统一使用现有渠道/分组/模型目录计费；不重算历史账单。隐藏已经不参与成本计算的调度美元兑人民币输入，保留旧字段/API 数据兼容。签到、运营中心、账号归档、必要支付/订阅差异、创作台/生图历史、邮件群发和发布来源继续保留。
- CI 的 `make test-frontend` 改为运行全量 Vitest；保留独立的快速关键测试目标，并补入备份页。回迁测试继续遵守 service TestMain 统一设置 Gin 模式；参数校验单测改用公网 IP 字面量，避免依赖外部 DNS。配额 SQL 的畸形 JSON 比较在事务私有临时表内执行，正常配置仍跑实际账户表，不禁用安全触发器。
- 前端全量 CI 补齐 Node 20 环境兼容：创作台编辑参考图恢复测试不再混用 Node Response.blob() 与 jsdom FileReader，而使用同一浏览器环境的 Blob；完整内容校验保留，创作台生产行为不变。
- 验证：后端全量 unit、财务/快照/备份/重试关键路径 race、vet、普通及嵌入前端的构建通过；真实 PostgreSQL/Redis 配额/欠费/调度集成及投影终检通过；前端398个文件3054项测试、类型检查、ESLint及生产构建通过；golangci-lint v2.14.0 为0 issues。256候选选择阶段局部基准为1.40–1.61微秒、1120B分配（旧健康分支约3.23毫秒、34.87MB），不代表线上请求速度倍数。详细证据见 `docs/ACCOUNT_QUALITY_SCHEDULING_CN.md`；本轮不等同生产 A/B、跨版本迁移或上线验收。

## 2026-10-23 发版 v0.2.38

- annotated tag `v0.2.38` 指向已推送主线的 `5754adef8a5f4b8eec2cffebe6f1a80763606f4f`，版本源为 `0.2.38`，包含充值优惠统一、配置保护修复与依赖安全补丁；无新增数据库迁移。
- 精确发布提交的 [CI](https://github.com/DoodleXu/sub2api/actions/runs/39946797248)（全量 unit、PostgreSQL/Redis integration、前端门禁、lint、shell 与 release-helper 检查）、[Security Scan](https://github.com/DoodleXu/sub2api/actions/runs/39946797251) 和 [Release](https://github.com/DoodleXu/sub2api/actions/runs/39948843082) 全部成功。候选核验通过后才创建并推送标签。
- [GitHub Release](https://github.com/DoodleXu/sub2api/releases/tag/v0.2.38) 于北京时间 2026-10-23 19:55:27 正式发布，非草稿、非预发布。下载包 `sub2api_0.2.38_linux_amd64.tar.gz` 的 SHA-256 与 `checksums.txt` 及 GitHub asset digest 一致：`35b4e5ddee814ecc813373b98e2bb43e9808f73f5f71263b79585820871fa01a`；包内二进制确认为 Linux/amd64 ELF，使用 Go 1.27.3 构建，提交号匹配发布标签。
- GHCR `ghcr.io/doodlexu/sub2api` 的 `:0.2.38`、`:0.2.38-amd64`、`:latest` 均核对为 `sha256:29f1d98cce42fd7c9d4899be2e635f532c167ab1263880dc640b7a7459498aaa`，平台为 `linux/amd64`，镜像版本与 revision 标签匹配发布提交。
- 首轮候选 `3d444b8ae` 的 CI 通过，但安全扫描发现已有依赖新披露的漏洞。已将 Go/CI/三个 Docker 构建镜像同步到 `1.27.3` 修复 `GO-2026-6809`，将 DOMPurify 更新到 `3.4.17`、follow-redirects 更新到 `1.16.1`；锁文件仅更新这两个 npm 包，安全例外清单保持为空。
- 补丁后本地后端全量 unit、golangci-lint v2.14.0（0 issues）、govulncheck 与嵌入前端的 Go 构建通过；前端 lint/typecheck、32 个文件 628 项 Vitest、生产构建通过，生产依赖 audit 的 high/critical 均为 0。7 项本地 shell 检查通过；本机旧 Python/Bash 不满足的 release-helper 测试已在 Ubuntu CI 通过。
- 升级后旧自定义满赠不再生效，旧档位不自动迁移；需要继续优惠时，请在官方“充值优惠阶梯”中配置。空阶梯无优惠，历史订单按原金额快照履约与退款。本轮完成 GitHub/GHCR 发版，未更新生产服务器。

## 2026-10-23 充值优惠统一使用官方阶梯

- 移除 fork 自定义“充值满赠”的管理端开关、档位编辑、表单读写和校验，以及充值页预览和后端下单的旧满赠回退；余额充值统一使用官方 `payment_recharge_bonus_tiers`、`payment_recharge_bonus_mode` 和活动文案，支持赠金与折扣。阶梯为空时无优惠，不再读取旧满赠配置。
- 兼容旧客户端：原 `payment_recharge_gift_*` / `recharge_gift_*` API 字段继续保留，响应固定停用，旧请求携带这些字段时忽略写入，其他配置仍可正常保存。数据库旧设置不删除，也不自动转换为官方阶梯（两套规则分别按最高赠送比例与最高金额门槛命中，语义不同）；需要继续开展优惠时，请在官方阶梯中明确配置。
- 历史订单的 `amount`、`bonus_amount`、实付金额及履约/退款链路保持原有快照语义；订阅订单不参与余额充值优惠。本节取代下方历史章节中“保留自定义充值满赠”的要求。
- 全面审核补齐官方阶梯接入的配置保护：保存前阻止重复门槛、非法金额/比例及不合法折扣，避免提交清洗静默丢弃档位；仍允许未完成的空行按官方约定不参与保存。设置 API 响应对官方阶梯增加数组结构与数值校验，畸形响应进入现有加载错误/禁止保存流程，缺省或 null 仍兼容为空数组。
- 验证：前端 7 个 Vitest 文件共 121 项用例（管理端/充值页/官方报价/设置响应归一化/支付方式/支付配置 store/i18n）通过，类型检查、改动文件 ESLint、生产构建通过；后端充值配置与下单、履约/退款/返利、支付/设置 handler 定向测试、API 契约回归及 `go build ./...` 通过。未执行生产部署、提交或推送。

## 2026-10-19 发版 v0.2.37

- annotated tag `v0.2.37` 指向已推送主线的 `73326128ba135c5d8918cf866bf13c26eb4cd3f1`，版本源为 `0.2.37`，包含下方健康调度、欠费保护、审核修复及发布预检清理。
- 精确发布提交的 [CI](https://github.com/DoodleXu/sub2api/actions/runs/39231392518)（全量 unit、真实 PostgreSQL/Redis integration、前端门禁、lint 与 shell 检查）、[Security Scan](https://github.com/DoodleXu/sub2api/actions/runs/39231392243) 和 [Release](https://github.com/DoodleXu/sub2api/actions/runs/39232806647) 全部成功。候选核验脚本通过后才创建并推送标签。
- [GitHub Release](https://github.com/DoodleXu/sub2api/releases/tag/v0.2.37) 于北京时间 2026-10-19 17:54 发布，为正式版、非草稿；附件为 `checksums.txt` 与 `sub2api_0.2.37_linux_amd64.tar.gz`。下载包 SHA-256 校验通过：`455894c4b88bc29195bbf43ccc80d7d4a72b5c58f5be439779d998c467594bf1`；二进制确认为 Linux/amd64 ELF64，包含预期提交、迁移249与新健康面板资源。
- GHCR `ghcr.io/doodlexu/sub2api` 的 `:0.2.37`、`:0.2.37-amd64`、`:latest` 已核对为同一 digest：`sha256:a3b873ec3b295ca72e086a2c449cf678fe60ddc3a3205cb0a2c97438159be76d`；平台、版本及 revision 标签均与发布提交一致。
- 本机后端全量 unit、`golangci-lint`（`0 issues`）、前端代码规范/类型检查、32个 Vitest 文件607项用例、前后端生产构建及7项 shell 检查通过。本机 Docker 在集成预检期间停止响应，未把该次本地失败或跳过计作通过；真实集成验收以发布提交的 CI 成功结果为准。
- 本轮完成 GitHub/GHCR 发版，未执行生产服务器更新。生产迁移、回滚及小流量验收仍按 `docs/ACCOUNT_QUALITY_SCHEDULING_CN.md` 执行。

## 2026-10-19：全平台健康调度与欠费保护


- 完整移除 OpenAI“达到限额后仍尝试调度”：开关、超频状态、优先层、限额绕过和专用回退均退出运行链路。旧章节仅记录历史；迁移249与输入清理剥离旧 extra 键，旧客户端仍可修改其他字段。
- 默认启用 `account_quality_scheduling_enabled`：原资格过滤后按健康等级、速度、负载、可信倍率及普通粘性/静态优先级排序。原高级权重只在关闭新排序时生效；关闭排序不撤销欠费保护或恢复失败重试。
- Redis跨实例保存每个账号代际/模型/能力/传输/流式/推理等级最多200条、24小时数据，优先15分钟；至少20条评估错误率、10条评估速度。转发边界去重，客户端和模型限流不惩罚账号整体健康。连续3次瞬时失败或至少20样本且50%瞬时错误触发60秒至5分钟冷却，单探测、两次成功恢复。
- HTTP适配器与WS逐轮接入观察和出站终检；已提交媒体任务查询/取消保持原归属，不混入生成测速。Antigravity独立的付费积分钱包切换保留，普通故障不再原地等待。
- 明确账号欠费优先于池模式和自定义错误码：原子停调、保留原备注并追加一次中文记录。数据库触发器维护代际和暂停所有权，后台刷新不能恢复；管理员手动恢复后旧请求不能再次停调。影子账号按母账号凭据快照处理明确欠费，普通手动暂停母账号不改变影子独立调度。
- 同一请求的失败排除集跨分组回退保持只增不减，遵守原换号预算、取消和安全重放约束。
- 管理API新增可选 `quality_scheduling` 与统一策略开关；旧客户端省略新开关时保持原值。迁移无列删除，旧版本普通编辑不能意外撤销欠费暂停。
- 审核修复：请求内成功 OAuth 轮换经数据库回读确认后，仅向当前请求开放新代际（含首轮 WS 取 token 与影子凭据）；管理员恢复、替换凭据及欠费暂停仍受终检保护。免费额度转付费积分使用一次专用出站许可，不放开普通429重试。
- 审核修复：原生 WS 与 HTTP 桥的后续轮次在出站前被拒绝时，携带当前轮安全重建的上下文；无法重建时关闭连接，禁止回退重放首包。V158 透传在提交响应及协议恢复前检查明确欠费；健康观察保留适配器的请求级/提供商级故障分类。
- 本轮审核修复验证：新增12组定向回归通过，后端全量 `go test -tags unit ./...` 复跑通过，service/repository/handler关键链路竞态检测通过。首次全量运行的既有计费内存用例略超阈值，独立连续3次及全量复跑均通过，未放宽断言。CI默认构建标签的静态检查仍报15项本轮修复前已有的错误返回值、空分支及重试退出遗留未使用代码问题；本轮新增代码未增加告警。未执行真实PostgreSQL迁移或生产发布。
- 发布预检清理已退出运行链路的单账号重试、模型容量重试与超频专用辅助代码及两个空分支，并修正测试关闭连接的错误处理；这些代码均已无生产或测试调用，不改变现有调度行为。版本源更新为 `0.2.37`，继续限定 `linux/amd64` 二进制及 GHCR 镜像。
- 验证与发布检查记录在 `docs/ACCOUNT_QUALITY_SCHEDULING_CN.md`，该文档本轮纳入版本控制。

本文用于记录 `DoodleXu/sub2api` fork 相对上游官方仓库 `Wei-Shaw/sub2api` 的定制功能差异，方便后续同步上游、迭代和 debug。

最后更新：2026-12-19

## 2026-10-15 发版 v0.2.36

- 发布包含上游 `v0.2.16` 合并与审核修复 `9ff41ec23`，版本源更新为 `backend/cmd/server/VERSION=0.2.36`；发布继续限定 `linux/amd64` 二进制和 GHCR 镜像。
- 合并后后端全量 unit、lint/vet/构建通过；审核修复后的 HTTP 恢复定向回归、lint/vet/构建和前端类型检查/生产构建通过。前端全量 3034 项通过、6 项旧备份归档页失败已记录；这 6 项不在既有发布 CI 的关键测试集合中，不删除或跳过现有门禁。
- 发布闭环：annotated tag `v0.2.36` 指向已推送默认分支的 `fbe50d4f3e373125f71aab42eff8cfc770726e73`；该精确提交的 [CI](https://github.com/DoodleXu/sub2api/actions/runs/38677424967)（含 unit/integration、前端门禁与 lint）、[Security Scan](https://github.com/DoodleXu/sub2api/actions/runs/38677424964) 和 [Release](https://github.com/DoodleXu/sub2api/actions/runs/38679277635) 全部成功。
- [GitHub Release](https://github.com/DoodleXu/sub2api/releases/tag/v0.2.36) 于北京时间 2026-10-15 12:06 发布，正式版本且非草稿；已上传 `checksums.txt` 与 `sub2api_0.2.36_linux_amd64.tar.gz`。下载归档 SHA-256 校验通过（`e19dd27507ceca79457598d05f4273110622509ba6c5a963d4ffd704ad350cf5`），并确认内含 Linux/amd64 ELF 二进制。
- GHCR 已验证 `:0.2.36`、`:0.2.36-amd64`、`:latest` 三标签指向同一单架构镜像 `sha256:cc0600bd28d83771b1ba050da7935ec0aa1d8618715cb86fd334d5318610580f`，镜像配置中的 `linux/amd64`、版本 `0.2.36` 和提交号与发布标签一致。

## 2026-10-15 上游同步审核修复

- 审核基于合并提交 `5d51f9600`，重点检查聚合模块冲突回迁、Gemini 缓存计费/资源归属、WS 分轮计费、账号错误处理与前端设置透传。
- 修复本次新增的 HTTP 密文恢复热路径开销：没有已知失效记录时不派生会话哈希，首次发生上游拒绝时再使用原始进场报文取键；后续请求仍只剥离本会话已被拒绝的密文，保持签名恢复与新密文隔离语义。
- 修复合并前已经存在的分组定价表单缺口：创建/编辑表单完整加载、克隆、校验和保存 `reasoning_effort_multipliers`，复用渠道定价的公共转换/校验函数；保存无关字段不会再清掉原有规则，空值可以明确清除，非正数与非有限值在提交前拦截。
- 定向验证：HTTP 签名恢复、密文剥离/状态存储与请求保真回归通过；分组页/推理策略/定价卡片 3 个 Vitest 文件、32 项用例通过，原有分组页 2 项失败恢复；前端类型检查与改动文件 ESLint 通过。前端全量 Vitest 为 397 个文件、3034 项通过，剩余 6 项失败均属于已复现的旧备份归档页用例；前端生产构建通过。后端 `golangci-lint v2.14.0` 为 `0 issues`，`go vet -tags=unit ./...` 与 `go build ./...` 通过；本轮未重复运行后端全量 unit，修改后的 HTTP 路径由定向回归覆盖。

## 2026-10-15 合并上游 v0.2.16

- 同步官方 release `v0.2.16`（`01842576b3d5c1e2545b5a99ad555d36e28ed306`，发布于 2026-10-13），先将本地主线快进到 fork 远端 `e7bff2a2b`，再从已合入的 `v0.2.14` 基线合并 release 增量；没有越过 release 合并上游 main。版本源保持 fork 的 `0.2.35`。
- 合入 Gemini 显式上下文缓存及存储费用预留、Vertex API Key/模型同步、Haiku 5.5、分组多语言、模型级临时冷却、Cline/Command Code 平台与统一协议路由，以及 Responses 结构化输入安全回退、WS 图片输入计费、Grok 空终态 failover 和界面异步请求修复。
- 预检与实际合并共 44 个冲突路径：28 个内容冲突、1 个 add/add、15 个 modify/delete。已删除的上游 service 拆分文件继续保持删除；账号/分组、Anthropic/OpenAI 网关增量迁入 fork 聚合实现，显式缓存费用公共逻辑独立放入 `gateway_cache_storage_billing.go`，Ent 与 Wire 重新生成。
- 保留签到、运营中心、人民币成本与账号利润、账号归档、Web 创作台、生图历史/管理、持久化邮件群发、支付签名恢复与订阅升级、Responses Lite、Agent Identity 凭据脱敏、超频继续调度和 `linux/amd64 + GHCR` 发布约束。复合分组共享目录解析新增精确公开别名及有效 Responses 路由过滤，`/v1/models` 暴露可用别名；fork 的非 OpenAI 分组（含复合分组）远程 Codex manifest 继续返回空列表，让客户端保留内置指令，不启用上游合成 manifest 的覆盖行为。
- 合并适配修复：计费预估允许省略 fork 的长上下文选项，缓存纯存储费用不计一次模型请求；GPT-6.1 Sol 订阅长上下文豁免贯通基础、标准与响应模型重定价以及账号统计成本。保留 OpenAI pool/超频和模型级 401 规则边界，WS relay 保留 fork 逐轮计费并补齐图片输入 token 累计。
- 全量回归补齐 Lite 搜索声明的请求头识别、HTTP 思考签名恢复与会话失效密文剥离，以及响应模型重定价之后再应用免费 Fast 标准档扣款的顺序。国产/OpenCode Claude 缺价继续返回可追溯的 `pricing_pending`，不会恢复上游静默零价落账；新增 service 测试不单独调用 `gin.SetMode`，统一由包级 `TestMain` 初始化。Lite 的严格参数校验在兼容规范化前执行，非法工具/推理结构和非布尔并行参数仍返回原有结构化 HTTP 400。
- 升级包含 `242_drop_platform_check_constraints.sql`、`242_group_i18n.sql` 与 `243`–`245` Gemini 缓存迁移；沿用仓库按完整文件名识别迁移的机制，同序号不同文件不改写历史迁移。未执行生产迁移、部署、推送、tag 或 release。

### v0.2.16 合并验证

- 前端类型检查、ESLint、i18n 完整性与生产构建通过；部署/运行时/网关环境、Caddy 缓存、release tag/candidate 和 simple mode 共 7 个 shell 检查通过。
- 前端最终全量 Vitest：397 个文件，3032 项通过、8 项既有失败。合并前基线独立复测确认已有 9 项失败：备份页归档 UI 6 项、分组推理倍率 2 项、用量 CSV 缺省占位符预期 1 项。本次修正 CSV 测试预期，并让新归档筛选测试兼容 fork 的 `archived` 项；其余 8 项既有失败保留记录，没有通过删除测试或覆盖 fork 页面掩盖。
- 定向网关、Gemini 缓存计费/恢复、GPT-6.1 Sol 长上下文豁免/重定价、Lite 搜索与严格参数校验、HTTP 思考签名恢复和 Gin 状态隔离回归通过；最终后端 `TZ=UTC go test -tags=unit -count=1 ./...` 全量通过，`golangci-lint v2.14.0` 为 `0 issues`，`TZ=UTC go vet -tags=unit ./...` 与 `go build ./...` 通过。
- 本地 Docker daemon 不可用，未运行 PostgreSQL/Redis 容器集成测试；数据库迁移仅通过源码及迁移执行器契约检查，实际升级仍需 CI/部署环境验证。

## 2026-10-07 合并上游 v0.2.14

- 同步官方 release `v0.2.14`（`0363b8cdba8cec3e2ba4b2dbd49c4481143fa55d`，发布于 2026-10-07）；fork 版本源继续保持 `0.2.30`，未执行生产迁移、部署、推送或重新发布。
- 充值赠送档位、模式和提示语迁入 fork 既有支付聚合服务、管理设置 DTO、订单落库和公开响应，保留 fork 的手续费、人民币币种、订阅升级抵扣及签名恢复令牌流程；`bonus_amount` 与到账金额继续区分记录。
- 修复支付渠道限额筛选使用折前充值金额的问题；充值赠送折扣和订阅美元转人民币汇率现在统一按最终支付金额评估渠道上限，避免可支付订单被错误拒绝。
- TypeSafe API Key 校验、`jev-latest` 默认模型、Composite 模型清单的 `/v1/models` 与 Codex manifest 分流、System One 内容审核文本收集、GPT-6.1 兼容和 inflight 预留扣款迁入 fork 聚合模块；上游拆分的 `setting_handler_update.go`、`admin_account.go`、`admin_group.go`、`gateway_usage_billing.go`、`openai_gateway_request_body.go` 继续保持删除，避免重复实现。`deploy/APPLE_CONTAINER.md` 继续删除。
- 支付公开恢复接口继续保留 fork 的签名 resume token 安全契约，因此未接入上游匿名 `/orders/verify` 限流测试路径；上游该测试文件已移除。
- 验证：后端 `go build ./...`、`TZ=UTC go test -tags=unit -count=1 ./...` 全量通过；前端 `vue-tsc --noEmit`、`pnpm run build`、支付页及赠送计算定向测试通过；`git diff --check` 通过。

## 2026-09-30 发版 v0.2.28 审核修复

- 修复同步上游 `v0.2.10` 后的 API Key 使用配置回归：API Key 模式继续生成 bearer token 配置，不再额外输出 OAuth `auth.json`；补充断言覆盖两种 API Key 路径。
- 保留 fork 对 Claude Opus 4.6 与 Sonnet 4.6 的模型元数据，同时跟随上游将默认 Claude 模型设为 5.5；修复 Claude Code OAuth 模拟遗漏显式 structured outputs beta、OpenAI Codex 有效未来重置时间被陈旧快照规则误丢弃的问题。
- 补齐 `cyber_policy_user_allowlist` 设置校验、持久化、回读和更新后即时缓存失效；扩展 API 设置契约快照记录新增字段。版本源更新为 `backend/cmd/server/VERSION=0.2.28`。
- 发版闭环：`v0.2.28` tag 指向 `afb128edf435d3dd641a22f550127b8520254c06`；该 exact SHA 的 `CI`（含 unit/integration）、`Security Scan` 和 `Release` workflow 全部成功。GitHub Release 已发布，`checksums.txt` 和 `sub2api_0.2.28_linux_amd64.tar.gz` 已上传，下载归档按 SHA-256 校验通过（`ed822e4d5f1ae6080ac17c143acdea829160ab66437bbaf1a80a44bcb384dbf7`）。集成测试中用户趋势排序用例改为先生成并声明完整日聚合覆盖，适配该查询不再回退扫描原始 usage log 的行为；本地 Docker 不可用，由 exact-SHA CI integration suite 验证通过。

## 2026-09-30 合并上游 v0.2.10

- 同步目标为官方 release `v0.2.10`（`2f3fed2fdb0787141294cec81487a5df30426f7f`），在 fork 当前 HEAD `12b701ad138a122ee444dee9b09475a4acb25fbc` 上合并；`backend/cmd/server/VERSION` 保持 fork 的 `0.2.27`。
- 冲突按“迁移上游行为、保留 fork 聚合结构”处理：模型路由、网关/WS、计费与定价、调度、风控配置、管理端 API 和 UI 行为接入已有模块；被上游拆分的实现不另行恢复为重复文件。
- 保留模型 allowlist 与复合路由公开别名语义、账号路由归属校验、Anthropic Sonnet 5.5 工具集 beta 清理、OAuth Responses beta 兼容、OpenCode 按可用模型生成配置，以及 fork 的内容审核白名单行为。临时数据库读取错误时继续保留最后一次成功的风险白名单缓存；测试统一由 `TestMain` 设置 Gin 全局模式。
- 部署 compose 文件采用上游当前配置。未执行生产迁移、部署、远程推送、tag 或 release。
- 验证记录：前端 `pnpm run build`（含 i18n 完整性与 `vue-tsc -b`）通过；`go test ./internal/service -count=1` 通过；后端 handler、repository、server 目标包全量测试通过；WebSocket/计费/路由、Sonnet 5.5、OAuth beta 和风险白名单定向测试通过。`git diff --check` 与 `git diff --cached --check` 通过。

## 2026-09-29 管理端账号成本/利润率展示修复

- 账号列表的 `成本/利润率` 列对 API Key 直接展示当天账号成本（`cost`），不再把用户扣费减去成本后的利润额误当作第一段数据；第二段继续展示基于用户扣费计算的利润率。OAuth 账号继续展示累计人民币成本。
- 验证：前端 `pnpm run check:i18n`、`pnpm run typecheck` 和 `git diff --check` 通过。

## 2026-09-24 合并后第二轮修复

- 备份恢复兼容旧记录：普通孤儿恢复任务缺少 `restore_started_at` 时回退使用 `started_at` 判断过期；归档恢复记录则建立新的保护窗口，避免迁移前旧记录被误清理。
- 内容审核保留语义与关键词两条输入视图：带 `<system-reminder>` 的语义片段整体排除，关键词检查保留提醒原文，避免本地关键词被提醒包裹时漏检；关键词命中优先于允许哈希。
- 管理设置保留 OAuth 调度倍率显式 `null` 与省略字段语义；网关失败响应保留机器可读状态；合成图片兼容测试使用有效最小 PNG；WS simple mode 在首帧和每轮结束复核计费窗口。
- 验证：备份恢复、提醒关键词和设置/WS/图片定向测试通过。后端服务全量 unit 仍有与本轮无关的计费、分组解析和错误别名历史失败，未宣称全量绿色。

## 2026-09-24 合并上游 v0.2.8

- 合入官方 release `v0.2.8`（`d7a82d78ca51d42be41cb4daa3510ea401defe9f`）；本次冲突部分按上游实现恢复，未保留会改变上游契约的 fork 分支行为。
- 仪表盘聚合与请求日志保留清理采用上游的首次聚合窗口、保留天数读取、分区删除、批次事务和 rollup 失效策略；保留 fork 的账号成本字段、设置仓储注入和现有聚合模块边界。
- 设置与 Claude Code 版本同步接入 fork 的系统设置模型、缓存失效和运行时依赖注入；OpenAI OAuth 调度倍率继续使用 fork 既有 `float64` 设置契约。`backend/cmd/server/VERSION` 保持 fork 的 `0.2.16`。
- 保留 fork 的签到、运营中心、成本核算、账号归档、Web 创作台、生图管理、Responses Lite、WS/网关兼容、人民币成本和支付安全等定制能力；未执行生产迁移、部署、远程推送、tag 或 release。
- 验证：`gofmt`、`git diff --check`、后端 `TZ=UTC go test -tags=unit -run '^$' ./...` 和请求日志保留、Claude 设置、仪表盘聚合定向测试通过。后端全量 unit 行为测试尚未作为本次合并的绿色门禁，既有 fork 与外部状态依赖失败需单独处理。

## 2026-09-24 合并后审核修复

- 修复内容审核引擎选择链路：TypeSafe 配置现在按生效引擎调用 `/v1/systemone`，OpenAI 仍调用 `/v1/moderations`；API Key 健康状态按引擎隔离，运行时切换不会污染在途请求。
- 补齐 `engine_meta` 的日志落库、查询回读、测试审计结果和配置视图，管理端测试 API Key 在省略引擎时也会使用当前生效引擎；保留 OpenAI 与 TypeSafe 的独立端点、模型和阈值配置。
- Wire provider 与网关测试辅助结构同步当前服务定义，恢复后端全量编译。验证：内容审核引擎/仓储定向测试、后端 `TZ=UTC go test -tags=unit -run '^$' ./...`、前端 `vue-tsc --noEmit` 与生产构建通过；reminder 语义和 OpenAI 调度 fallback 仍有合并前可复现的既有测试失败，未归因于本修复。

## 2026-09-20 合并上游 v0.2.7

- 合入官方 release `v0.2.7`（`aea725f2ea644d5592d0bbb1d63b607efa7e200a`，发布于 2026-09-19）；合并前 `git merge-tree --write-tree` 预检识别 11 个冲突路径。
- 冲突继续采用“移植行为、不恢复上游拆分文件”的聚合模块策略：保留 fork 的 Grok 媒体账号归属、归档/调度和计费 claim，保留账号仓储归档/影子账号/成本语义，保留 OpenAI 网关 Responses Lite、错误脱敏、逐轮计费、failover 与平台兼容行为；上游修改的 `openai_gateway_request_body.go` 继续保持删除，避免拆分文件与 fork 聚合实现重复。
- 版本源 `backend/cmd/server/VERSION` 保持 fork 的 `0.2.15`，未跟随上游版本回退；新增 Seedance 原生 API、插件 host services/status bridge、Gemini/Anthropic 兼容、兑换记录分页、支付与前端交互修复随上游进入主线。
- 冲突解决后无未合并索引，`git diff --check` 通过；后端 `go build ./...`、前端 `pnpm exec vue-tsc --noEmit`、`pnpm run build` 通过。后端 `TZ=UTC go test -tags=unit -count=1 ./...` 目前唯一失败为新接入的 `TestSeedanceHandlerLifecycleAndOwnership`：创建请求已转发，但状态轮询在测试夹具中返回 404，需后续补齐 Seedance 专用任务绑定迁移；其余包通过。未执行生产迁移、部署、远程推送或重新发布。
- 全面审核修复：Seedance 创建纳入媒体权限、内容审核、并发 slot 与 `OpenAIEndpointCapabilitySeedance` 选号；状态/删除请求恢复 durable owner resolve，并允许绑定的 OpenAI Seedance 账号按专用 capability 复核，`TestSeedanceHandlerLifecycleAndOwnership` 通过。服务层 `TestSeedanceNativeForwarding` 仍因测试夹具未初始化 gateway config 触发 nil panic，需单独修复测试夹具。

## 2026-09-20 审核后修复

- 插件管理菜单开关补齐管理员更新请求、保存响应、设置持久化及回读、公共设置和 HTML 注入链路；省略字段保留原值，默认关闭，仍仅控制菜单显示、不改变插件运行状态。补充开启/关闭/省略字段及公共设置注入回归测试。
- 发布候选检查补齐上游暂停账号 OAuth 刷新修复：手动暂停调度的 active 账号继续刷新凭据，保留已删除、已归档及母账号归档过滤，避免暂停期间令牌过期；数据库查询与上游服务及集成测试契约对齐。
- Seedance 创建复用持久化视频任务登记，登记成功后才返回上游任务 ID；Redis 绑定和快照丢失后仍可解析归属与领取计费 claim。任务查询同时校验创建分组；Seedance token 计费接回用量持久化、失败释放 claim 和成功完成标记，仍不使用 Grok 按秒计价。
- 将上游响应归属写入的取消隔离和 DeepSeek Responses 图片工具输出转换接入 fork 聚合实现；保持状态字段清理、工具调用参数字符串和 fork 网关结构。
- 修正 Seedance 测试配置，补持久化任务、Redis 丢失、登记失败及归属隔离回归；移除新增 service 测试中的 Gin 全局模式修改，沿用 TestMain 的统一配置。
- 修复前端订阅开关的路由/菜单接线和购买入口文案、账号部分刷新警告，以及订阅批量操作/批量指派、当前用户搜索、输入变化即时清除指派目标。批量指派 DTO 对齐后端逐用户结果，保留 fork 的全量周额度重置和扩展订阅类型筛选。
- 前端此前 13 个失败在合并前 `0a9c6a323` 同样复现，本次一并修复；前端全量 Vitest 322 个文件、2399 项通过。后端 `TZ=UTC go test -tags=unit -count=1 ./...`、`go vet -tags=unit ./...`、`go build ./...`，前端生产构建（含 vue-tsc 和 i18n 检查）、全量 lint 及 `git diff --check` 均通过。持久化路径使用仓储替身验证，未执行真实数据库集成测试、浏览器验收或真实 Ark 调用。未执行提交、推送、生产迁移、部署或发布。

## 2026-09-16 合并后审查修复

- 补齐 Ops 带内错误语义：非流式响应按 `stream=false` 记录，请求级错误按逻辑状态码落库，不继承先前尝试的上游错误和 `skip_monitoring`；此前已恢复的上游错误仍单独保留遥测，沿用 fork 的 WS 逐轮快照处理。
- OpenAI 账号测试模型选择器恢复“上游显示名、本地目录显示名、原始模型 ID”的回退顺序，复用现有名称解析能力，不改写共享发现缓存；本地补充的图片模型使用相同命名规则。
- 更正 Antigravity 审查结论：当前混合工具过滤与上游 `v0.2.5` 一致，保留客户端函数、移除混用的内置搜索/执行工具；修正兼容与原生 Gemini 转发测试的旧预期，同时验证仅内置工具场景仍保留搜索。没有重新启用 `includeServerSideToolInvocations`。
- 同步 OpenAI Fast/Flex 策略新增的“省略 tier”文案与说明到运行时中英文语言资源，避免模块化资源已更新但页面仍缺少翻译。
- 修复合并上游 `v0.2.5` 时 `frontend/src/views/user/KeysView.vue` 的冲突解错（测试跟随上游、生产代码留在 fork 旧版）：恢复上游的用户 Key 批量编辑（选中态、清除选择、`DataTable` 选择列与 `BulkEditKeysModal` 接线）、创建 Key 的厂商选择（`KeyGroupProvider` 分组过滤、平台图标、空分组与默认厂商回退）、编辑/筛选/分页/排序时清理选中，以及额度重置后同步 `quota_exhausted → active` 的表格行与表单状态。
- 同一处合并保留 fork 定制：编辑态与表格内换组继续使用 `group:<id>` / `subscription:<id>` 绑定值解析（含订阅分组 `legacySubscriptionBindingOption` 兼容）、创建态下拉保留有效订阅下标以便多订阅时显式绑定（服务端 `resolveAPIKeyBinding` 仍可自动解析单一订阅）、`selectedKeySupportedModels` 与有效订阅加载不变。
- 状态修正（2026-09-16 发版前全量修复）：本节此前记录的“handler/service 仍有 43 个顶层用例失败”已全部定位并修复，失败根因统一为「合并 `v0.2.5` 时测试跟随上游、生产代码留在 fork 旧版」；详见下方「2026-09-16 发版前 CI 全量修复」小节。
- 前端 `KeysView.vue` 合并修复验证：`vitest run` 门禁套件（`localeKeyCompleteness`、`BulkEditKeysModal`、`api/client`、`KeysView` 24 项、`LinuxDoCallbackView`、`WechatCallbackView`、`PaymentView`、`PaymentResultView`、`ProfileInfoCard`，共 159 项）全绿，`vue-tsc --noEmit`、`eslint src/views/user/KeysView.vue src/i18n` 与 `git diff --check` 通过；i18n 无需新增键，`keys.bulkEdit.*`、`keys.providerLabel`、`keys.providers.*`、`keys.providerHints.*`、`common.noGroupsAvailable` 已在合并时随模块化资源进入 en/zh。

## 2026-09-16 发版前 CI 全量修复

- 背景：`v0.2.12` / `v0.2.13` / `v0.2.14` 三次发版都在 `release.yml` 的 `verify_release_ref` 阶段失败——该 Job 硬性要求 tag 指向的 commit 存在成功的 `backend-ci.yml` 与 `security-scan.yml` 运行记录，而 main 自 2026-09-15 合并上游 `v0.2.5` 起 CI 一直为红。本次把 CI 修到全绿后发布 `v0.2.15`。
- 根因：合并 `v0.2.5` 时冲突解决方向不一致——**测试文件跟随上游新版，生产代码保留 fork 旧版**，另有 9 个上游函数因调用点未接回而被 golangci-lint 判为 `unused`。修复策略仍是「移植上游行为、不恢复上游拆分文件」，把行为补进 fork 聚合模块。
- Codex 直连生图（上游 `c0d511937`）：`forwardOpenAIImagesOAuth` 恢复 `direct := usesCodexDirectImages(upstreamModel) && !isOpenAIImagesForceResponses(ctx)`，OAuth 图片请求对 `gpt-image-1.5`/`gpt-image-2`/`gpt-image-2.5-*` 走原生 `/backend-api/codex/images/generations|edits`（404/405 回退 Responses 工具），主控模型错误不再冷却整个图片账号池；`testOpenAIImageOAuth` 与真实转发同路由；图片计费明细补 `image_cache_read_tokens`，`mergeOpenAIUsageNonZero` 同步合并该字段。
- Grok 媒体（上游 `b97a798eb` / PR #6661）：恢复槽位 `releaseAccount()` 的 eager 释放（循环起点、资格探测拒绝、转发闭包与 `ReleaseFunc` 包装）、视频任务所有权隔离（跨账号查询 404）、选号失败错误分类 404（保留 fork 的基础设施故障 503）、快照缺失但状态自带 `video.duration` 时仍一次性计费。
- OpenCode Go（上游 `242907854` / `7c008bd8c`）：恢复 `TestAccountConnection` 的平台分发与 `testOpenCodeGoAccountConnection`、`shouldForwardOpenAIResponsesViaRawChatCompletions` 的 OpenCode 提前返回、以及 `applyOpenCodeSessionHeader(..., openCodeSessionHintBody(promptCacheKey))` 在转发/透传/cc_pipeline 三处的调用点；请求体重复键判重按上游 raw-slice 版接回 `hasDuplicateJSONObjectKeys`。
- OpenAI WS v2（上游 `613722eee`/`e4c369bd5`/`d0ca057ca`/`cd1ee1d1a`/`bed1e3c36`）：HTTP 转发的执行作用域改回从改写前的原始请求计算并传入 WSv2；WS 接入的会话状态键按执行作用域覆盖；被抢占连接先发关闭帧再取消；轮次重试强制新建连接，轮次预检 ping 放宽到探活超时。
- 设置与订阅（上游 `9d475f9ed`/`3d6c20772`/`ab3b398b5`/`e3cce574d`）：恢复 `subscription_enabled` 三态开关（公共设置、管理端 DTO、默认值、审计 diff、注入载荷）与 `payment_balance_disabled`；订阅批量指派恢复前置参数校验（`required,min=1,max=100,dive,gt=0`）；分组峰值倍率非法值返回 400；订阅续期改行锁串行化。
- OpenAI Fast 策略（上游 `8e7954438`）：新增 `missing` 档位语义——请求省略 `service_tier` 且命中 `missing` + `force_priority` 规则时注入 `priority`（HTTP body 与 WS `response.create` 两条路径），并把 `missing` 加入校验白名单。
- 其他后端修复：OAuth 输入项剥离 `internal_chat_message_metadata_passthrough`（同名用户内容不动，覆盖转换/透传/compact/WS 四条路径）；OpenCode 无显式定价时不再按 Claude 兜底价计费 `claude-*`；`openAICodexWindowResetAt` 在缺少绝对重置时间时按 `codex_usage_updated_at` 锚定 `codex_*_reset_after_seconds`；`NormalizeOpenAICompatiblePlatform` 放行 `PlatformOpenCodeGo`；渠道路由监控 `date_bin` 原点改用常量插值固定为 UTC。
- golangci-lint `unused` 9 处全部接回调用点：`writeModelsListResponse`（`gateway_handler.go` 6 处）、`openCodeSessionHintBody`、`hasDuplicateJSONObjectKeys`，以及 `openai_images_direct.go` 的 6 个图片直连符号。
- 前端：恢复 `KeysView.vue` 批量编辑与创建厂商选择（见上节）；`client.ts` 在刷新端暂时不可用（网络错误 / 429 / 5xx）时保留会话并返回真实状态与 `TOKEN_REFRESH_UNAVAILABLE`，不再误清会话跳登录。
- 保留的 fork 定制：图片输入安全校验（SSRF、远端 URL 预算、体积上限、重复 mask）与独立严格入口 `validateOpenAIImageInputURL`；图片首输出延迟、生图归档正文、ops 代理快照、订阅绑定值语义、Agent Identity 脱敏、Responses Lite、WS 路由状态缓存、逐轮计费、人民币成本、签到、运营中心、账号归档、Web 创作台、生图管理均未改动。
- 唯一的行为放宽（需知悉）：请求解析路径对「显式声明受支持 `image/*` 且字节无法本地嗅探」的内联图片按声明放行（合成测试数据需要）；未声明、声明为非图片类型、声明与字节不符仍然拒绝。
- 验证：后端 `go build ./...`、`go test -tags=unit ./...`、`go test -tags=integration ./...` 全部退出码 0、零失败；前端 `lint:check`、`vue-tsc --noEmit`、17 个门禁 Vitest 文件（170 项）全绿；`gofmt -l`、`git diff --check` 与 CI 的 6 个 shell 检查脚本均通过。golangci-lint 本地未安装，`unused` 以「非测试代码引用」标准核验，最终以 CI 结果为准。

## 2026-09-15 合并上游 v0.2.5

- 合入官方 release `v0.2.5`（`86f93c28ee34cc74b629dafb748bd5ac5ca8c5ea`）；合并前按 `git merge-tree --write-tree` 预检识别 75 个冲突路径（54 个内容冲突、21 个 modify/delete 冲突）。
- 内容冲突继续采用 fork 聚合模块策略，以 fork 现有实现承载签到、运营中心、人民币成本、账号归档、Web 创作台、生图管理、Responses Lite、支付安全和 OpenAI 调度/计费等定制行为；上游重新拆分且 fork 已删除的 handler/service/deploy 文件保持删除。
- 同步上游订阅批量操作、OpenCode Go 平台、站点订阅开关、Grok 媒体账号选择、渠道监控日期聚合和相关前后端测试；重新生成 Wire，并保持 `backend/cmd/server/VERSION` 的 fork 版本。
- 验证结果：后端 `go build ./...` 通过；前端 `pnpm run build`（含 i18n 检查、`vue-tsc -b` 和 Vite 构建）通过。定向后端 unit 套件可编译运行，但仍有依赖 Redis/外部状态及 fork 与上游既有语义差异的失败，详见本次同步记录；未执行生产迁移、部署、远程推送、tag 或 release。
- 合并后审核修复：恢复 OpenAI WS 转发参数契约，补回订阅批量操作的参数校验与幂等重放，计费模式解析改为使用调用方设置，并让普通平台的 `/models/:model` 保留列表元数据后返回单模型对象。后端相关定向测试和前端站点计费模式测试通过。
- 二次审核修复：恢复合并时被 fork 侧实现覆盖的 OpenAI WS 执行作用域与会话隔离语义——HTTP 转发的执行作用域改回从改写前的原始请求计算并传入 WSv2 转发；WS 接入的会话级状态键、会话抢占与 `store=false` 连接绑定统一改用执行作用域键（线程标识优先，其次显式 session，无声明身份时沿用 fork 的会话哈希/首帧 `prompt_cache_key`）；被抢占连接先发关闭帧再取消；轮次重试强制新建上游连接，并把轮次预检 ping 放宽到探活超时。fork 的 WS 路由状态缓存、Agent Identity 脱敏、HTTP bridge 与逐轮计费行为保持不变。
- 二次审核修复：移植上游 Fast 策略的 `missing` tier 匹配，仅显式 `missing` 规则把省略 `service_tier` 的请求强制为 `priority`；legacy `all`/空 tier 规则仍只作用于显式选择的档位。

## 2026-09-14 HashPay 加密货币支付网关

- 内置支付 provider 新增 HashPay：按 `METHOD + path + timestamp + body` 规范使用商户 RSA 私钥签名创建/查询订单，并通过 RSA-OAEP-256 与 AES-256-GCM 解密支付成功回调。
- HashPay 商户 ID、私钥、API 地址和结算币种复用支付服务商实例配置；私钥按敏感字段处理，待支付订单存在时禁止修改商户身份和密钥。新增 `/api/v1/payment/webhook/hashpay` 回调入口。

## 2026-09-12 v0.2.9 账号成本展示修复

- 修复管理端账号列表强制使用 `lite=1` 后紧凑 DTO 漏传 `total_cost_cny`、`total_account_cost`、`cost_cny_per_usd` 和 `cost_stats_pending`，导致所有账号“每刀成本”显示为 `-`；成本账本与计算口径保持不变。新增 handler 回归断言覆盖紧凑列表字段。

## 2026-09-11 v0.2.4 合并后全面修复

- 恢复官方 simple mode 分组管理契约：Handler 仅负责模式门禁、请求清洗和 DTO 映射，删除动作通过 `AdminService.DeleteGroupIfEmpty` 能力执行；高级调度、倍率、订阅和模型清单配置在简单模式下继续 fail closed。
- 补齐 Codex 模型清单多账号 failover 与普通 `/models` pinned manifest 路由：清单错误按账号调度策略继续切换，普通和 Codex 模型端点统一遵守 OpenAI 分组 pinned models 行为。
- 收紧 OpenAI WebSocket 模型校验：首帧、`session.update` 与后续 `response.create` 均执行分组白名单校验，保留大小写变体/重复 `model` 键并拒绝冲突值，阻断通过 session model 轮换绕过白名单。
- 修复 OpenAI compact/failover 与流处理观测：compact fallback 的 retry、HTTP error、failover 事件统一携带实际代理快照；已产生语义输出后收到 `response.failed` 会记录 `stream_failed`，且账号健康副作用保持幂等；确定性 `model_not_found` 在账号耗尽后保留脱敏后的结构化 400。
- 修复 WS cyber 与会话隔离：终态 usage 可补全先写入的 cyber 标记，普通错误不再误标 cyber；rate-limit 早退前完成 cyber/usage 解析；HTTP bridge 优先使用首帧 `prompt_cache_key` 建立连接内隔离哈希，避免相同 header session 的并发连接串用 turn state。
- Claude OAuth 请求中的 billing `cc_version` 与实际 User-Agent 版本保持一致；Antigravity LoadCodeAssist 请求测试按上下文实际 IDE 版本断言。Redis session 与外部服务降级相关 unit 包已纳入本轮验证；当前环境没有 Antigravity/Google 实际凭据，因此未执行真实 Google 上游调用。
- 本轮基于已合入的 `refs/tags/upstream/v0.2.4` 本地基线修复；未新增上游合并，未执行生产迁移、部署、远程推送、tag 或 release。

## 2026-09-10 合并上游 v0.2.4

- 合入上游 release `v0.2.4`（`5de5e2bed035d43591a2e10e51f420ef6a84eb98`），同步 MiniMax 一等平台、OpenAI Image 2.5、HTTP/2 PING 保活、Grok 媒体生成资格、渠道监控用户排行隐藏、周成本展示、代理部分更新与日期校验等能力。
- 合并前预检识别 27 个冲突路径（16 个内容冲突、11 个 modify/delete 冲突）；继续采用“移植行为、不恢复上游拆分文件”的聚合模块策略，将设置、代理、网关模型、图片和 WebSocket 增量迁入 fork 实际模块。
- 保留 fork `backend/cmd/server/VERSION=0.2.8`、非 OpenAI 组不下发远程 Codex manifest、Grok 客户端工具缓存显式 opt-in、Agent Identity 脱敏、Responses Lite、生图/WS 逐轮计费、人民币成本、账号归档、签到、运营中心、Web 创作台和生图管理；Apple Container 文件继续保持删除，部署维持 Linux/Docker/GHCR 约束。
- 分组模型列表统一调用 service 层 `GroupModelAllowlist.FilterForListing`，避免 Handler 重复实现白名单业务逻辑；通配条目按候选来源展开，Antigravity 原生模型列表同步受白名单约束。
- 验证结果：后端 `go build ./...`、v0.2.4 相关 handler/service 定向测试通过；前端 `vue-tsc --noEmit`、定向 Vitest 和生产构建通过。后端全量 unit 及前端全量 Vitest 仍有合并前基线可复现的 Codex manifest、WebSocket、账号/分组界面和 i18n 测试缺口，本次未扩大失败集合；未执行生产迁移、部署、远程推送、tag 或 release。

## 2026-09-09 合并上游 v0.2.3

- 合入上游 release `v0.2.3`（`8fa67d477d6651a744754392a8982ea589c26ae6`），保留 fork 定制能力。
- 分组模型列表迁移为上游 `ModelAllowlist` 能力，认证与统计定价调用显式传递能力参数。
- 分组创建/更新已接入 Codex 模型清单能力模块：创建路径拒绝直接启用，更新路径按平台归一化并校验活动 OpenAI 账号归属；业务服务只依赖该能力的规范化/校验接口。
- Wire 已重新生成；后端 `go build ./...`、前端 `vue-tsc --noEmit` 和前端构建通过；Codex 清单、简单模式、Grok 媒体资格、账号复制与 WebSocket relay 定向测试通过。
- `internal/service` 全量套件仍有跨模块既有/环境耦合失败（Astra/OpenAI 请求清洗、WebSocket、图片回填、Gin 全局状态、支付夹具等），未发现与本次 Codex 清单迁移直接相关的失败；未执行生产迁移、部署或远程推送。

## 2026-09-06 合并上游 v0.2.1

- 合入上游 `v0.2.1`（`578785ee7fb35030b094b69624efe25670a36f5f`）的 GPT-6 Astra 能力同步、Codex ultrafast、Claude CLI 版本配置、上游请求标识、定价热加载、OpenCode 会话转发、图片 URL 回填及支付对账等更新。
- 冲突按 fork 聚合模块方案处理：保留 `backend/cmd/server/VERSION` 的 fork 版本、用量/网关聚合文件、Responses Lite、生图与 WebSocket 计费、签到、运营中心、人民币成本、账号归档、Web 创作台和生图管理；上游重新拆分且 fork 已删除的文件继续删除。
- 合并前 `git merge-tree --write-tree` 识别内容及 modify/delete 冲突，已按确认方案解决；未执行生产迁移、部署或远程推送。

## 2026-09-04 系统设置白屏恢复

- 管理端系统设置 API 对 GET/PUT 响应中的数组字段执行完整结构校验：`null` 或旧版本缺省字段继续归一化为空数组；错误容器或错误元素 fail closed，由设置页显示持久错误、禁用全量保存，运营中心在设置未成功加载时同样禁止保存签到规则，避免把畸形响应静默转换为空配置后覆盖支付方式、自定义端点等既有数据。
- 网页工作台端点和支付类型计算保留局部防御；动态路由 chunk 首次加载失败继续自动刷新，短时间内再次失败则进入随主包加载的可见恢复页。恢复目标通过 URL 解析后严格校验同源，阻断反斜杠绕过的开放重定向；恢复页加入 backend mode 匿名白名单，确保登录 chunk 失败时也能显示。
- 验证结果：前端 typecheck、相关文件 ESLint、定向 Vitest（5 个文件、105 个用例）、全量 Vitest（2014/2014）和生产构建通过，`git diff --check` 通过；本地浏览器验证恢复页桌面/390px 移动端布局、同源返回和反斜杠跨域地址回退均正常。未执行生产部署、远程推送、tag 或 release。

## 2026-09-02 合并上游 v0.2.0

- 以 `refs/tags/upstream/v0.2.0`（`aa236488351eb71e120fc2b6fb32e36b0374c918`）为同步目标，采用“移植行为、不恢复上游拆分文件”的聚合模块策略。
- 合入 OpenAI Fast 分组策略、免费 Fast 按 Standard 价格计费、按模型 reasoning effort 映射及超限拒绝/降级、Kimi 原生 Responses、Claude Fable 5.1、定时自动化无 call ID 启动、模型定价弹窗与 API Key 缓存身份修复。
- 保留 fork 的 `backend/cmd/server/VERSION=0.1.268`、Agent Identity 脱敏、Responses Lite、图片/WS 逐轮计费、人民币成本、账号归档、签到、运营中心、Web 创作台、生图管理及高级调度语义。
- `admin_group.go`、`gateway_usage_billing.go`、`openai_gateway_forward.go`、`openai_gateway_passthrough.go`、`openai_gateway_request_body.go`、`openai_gateway_usage.go` 继续保持删除；上游 Fast、CN Responses、计费行为迁入 fork 聚合模块。
- 保留上游 WebSocket terminal 前关闭失败判定、API Key 缺省不合成 `instructions`、Anthropic fallback beta 清理和 `model_not_found` 冷却语义；Kimi 适配测试改为原生 Responses 契约。
- 本次合并前预检识别 17 个冲突路径（11 个内容、6 个 modify/delete），已按冲突方案处理；迁移文件按完整文件名保留，未执行生产迁移、部署或远程推送。

### v0.2.0 合并验证

- 已重新生成 Wire；`TZ=UTC go test -tags=unit -count=1 ./...` 后端全量 unit 通过，包含合并后补齐的国产协议与 WebSocket 中继回归。
- 前端 `npm run typecheck` 与 `npm run test:run` 通过（274 个测试文件、1995 个用例）；测试期间仅有既有 Browserslist、localStorage 与预期 jsdom stderr 提示。
- 合并提交前 `git diff --cached --check` 通过；未执行生产迁移、部署、远程推送、tag 或 release。

### v0.2.0 合并后审核修复

- 修复 WebSocket v2 relay 未保留上游终态 `service_tier` 的计费元数据缺口；原生 WS、ingress WS 与 passthrough WS 现在统一向 `OpenAIForwardResult` 传递实际上游终态 service tier，避免把请求侧 priority 错当成实际上游计费档位。
- 补齐 WS 各入口的 `requested_reasoning_effort` 传播，保留策略降级前的用户原始请求值，贯通逐轮用量日志与最终转发结果。
- 恢复上游先发裸 `error`、随后 EOF/断连时的 pending turn 终态结算，避免错误响应已经透传但逐轮计费/用量回调永远不触发；新增回归测试并将 idle-timeout 测试时钟计数改为原子操作以消除 race。
- 审核修复验证：后端 `TZ=UTC go test -tags=unit -count=1 ./...`、`TZ=UTC go vet -tags=unit ./...`、WS relay 定向 race 测试全部通过；前端 `npm run typecheck`、`npm run lint:check`、Vitest（274 个文件、1995 个用例）和 `npm run build` 全部通过。未执行生产迁移、部署、远程推送、tag 或 release。

## 2026-09-01 当日修改审核修复

- 审核基线固定为 `refs/tags/upstream/v0.1.184`（`e98ef32eb29aecd30d1def615912ec4dc93173f3`）；今日 fork 提交为 `af9b45157`，上游合并提交为 `5f656898c`。继续采用“移植行为、不恢复上游拆分文件”的聚合模块策略。
- 补齐合并后遗漏的 OpenAI/Composite 路由兼容层：Composite 按 group 隔离模型归属、缓存失效与 fallback；Responses reasoning 回放清洗；TTFT/Images OAuth cooldown 设置路由；WebSocket 与非流式终态 failover；Grok metadata 数字精度保持；service tier 以实际计费账户为准。
- 恢复国产配额探测器的 singleflight 共享抓取与成功/失败缓存 TTL；SMTP `use_tls` 支持省略与显式 `false` 的三态语义，并对测试邮件站点名做 HTML 转义；UpdateGroup 对 nil 字段执行真正的部分更新，保留 fork 组策略。
- 用量日志领域模型、SQL 查询/插入/批量写入、统计过滤、DTO 和夹具统一为 63 参数契约，贯通 `requested_reasoning_effort` 与 `native_compaction_v2`，历史 NULL/旧记录保持可读；未执行生产迁移。
- UsageProgressBar 恢复 75/90 阈值、fixed/auto 标签布局契约；保留签到、运营中心、人民币成本、账号归档、Web 创作台、生图管理、Responses Lite、支付安全及 OpenAI 调度/计费等 fork 定制能力。
- 审核修复管理端充值满赠配置：非法档位数据不再静默清空已有档位，保存时明确阻止并提示；补充满赠计算单元测试，保持按满足条件的最高赠送比例计算并四舍五入到分。
- 管理端充值满赠配置改为独立一行的可视化档位编辑器，支持按充值门槛填写赠送比例、动态添加/删除档位，保存仍使用 `payment_recharge_gift_tiers` 数组契约。
- 修正用量日志与用户分组迁移的重复 `231_` 前缀风险：保留原始迁移文件名不变（迁移表按完整文件名记录），同时收紧 OpenAI WebSocket HTTP bridge 辅助函数的类型化参数契约。
- 修复 WebSocket `cyber_policy` 误触发账号健康副作用：公共副作用入口统一跳过请求级策略拒绝，错误解析器同时支持顶层 `error` 与 `response.error`；补充 `response.failed`、`error` 和账号副作用回归测试。
- 验证结果：后端 `go test -tags=unit ./... -count=1`、`go vet -tags=unit ./...`、`make test-integration` 全部通过；前端 lint、typecheck、Vitest（272 个文件/1974 项）和 build 全部通过。`golangci-lint` 当前环境未安装，浏览器视觉验收未执行；未执行生产迁移、部署、push、tag 或 release。
- 本轮未执行生产 D1 migration、Worker 部署、GitHub push、tag 或 release；提交按逻辑拆分并保留在本地工作树。

## 2026-08-30 订阅升级反滥用控制与 API Key 换组告警

- 订阅升级服务端要求目标套餐单价严格高于来源订阅的已付日均单价；同套餐/低价套餐不再产生折抵升级订单。
- 升级订单履约前重新计算来源订阅的折抵金额和剩余天数，并拒绝已耗尽日/周/月额度的来源；待支付/履约中的升级订单通过 `upgrade_claim_active` 在 API Key 认证中冻结来源订阅用量，避免继续消耗后再折抵。快照变化时以 `UPGRADE_CREDIT_STALE` 拒绝履约并释放占用，要求重新下单；创建订单时继续使用持久化占用避免并发重复申领。
- 当来源订阅日/周/月额度使用率达到 90%、折抵达到目标价 90% 或应付金额触及最低支付额时，写入结构化 `payment.upgrade_risk` WARN 事件，包含订单、用户、订阅、套餐和风险原因（不含支付凭据）。
- 用户自助编辑 API Key 时，禁止将仍绑定有效订阅的 Key 切换到非订阅/钱包分组；管理员专用的 `AdminUpdateAPIKeyGroupID` 不受该自助限制。拦截事件写入 `api_key.binding_risk` WARN 并保留现有审计日志。
- 管理端 `/admin/ops` 的“系统日志”表展示上述风险事件，并在详情中显示 `risk_code`、订单/订阅和目标分组；事件同时保留在 `ops_system_logs`，并按现有日志配置输出到服务标准日志。

## 2026-08-31 放开 API Key 自助换组

- 用户自助编辑 API Key 允许在订阅分组与非订阅/钱包分组之间切换；切换到非订阅分组时自动清除 `subscription_id`，仍保留目标分组权限校验。
- 删除 `API_KEY_SUBSCRIPTION_SWITCH_BLOCKED` 自助拦截及其告警逻辑；订阅升级订单的额度折抵和履约风控保持不变。

## 当前对比基线

| 项目 | 当前值 | 说明 |
| --- | --- | --- |
| Fork 远端 | `origin = DoodleXu/sub2api` | 当前工作主线 |
| 上游远端 | `upstream = Wei-Shaw/sub2api` | 官方原版仓库 |
| 本轮开发基线 | `1b6300d2d` | fork v0.2.41 发布记录；同步分支 `sync/upstream-v0.2.25` |
| 当前已合并上游 release 基线 | `refs/tags/upstream/v0.2.25` -> `348997267d756eab5729bb6b78a275a15d18796a` | 2026-11-25 完整同步目标 |
| 已核对的上游最新 release | `refs/tags/upstream/v0.2.25^{}` -> `348997267d756eab5729bb6b78a275a15d18796a` | 2026-11-24 发布；2026-11-25 核对 GitHub Releases latest |
| fork 相对上游 release 差异 | fork 仍保留自定义功能差异 | 业务差异继续按能力模块保留；网关、OpenAI、管理端与用量仓储主流程已回到官方拆分文件布局（2026-11-25），fork 扩展放在独立文件或官方文件内的明确分支。继续保留 `linux/amd64 + GHCR` 发布约束、签到、人民币成本、Responses Lite、支付安全与 OpenAI 调度/计费语义 |

### v0.1.184 合并记录

- 合入 Codex 路由模型目录与能力同步、原生 compaction 用量记录、映射前推理强度展示、公共分组访问控制、智谱 GLM Coding Plan、Ollama Cloud 用量窗口、可配置 OpenAI 图像工具冷却和管理员 TTFT 设置等上游能力。
- 上游新增行为涉及网关稳定性、WebSocket、额度重置、时区解析、计费 service tier、Grok/Anthropic 兼容与支付展示；fork 聚合模块保留既有人民币成本、账号归档、图片历史、Web Console、运营中心和高级调度语义。
- 上游拆分的 handler/service/repository 文件继续保持删除，增量行为以 fork 聚合文件为承载；`backend/cmd/server/VERSION` 保持 fork 的 `0.1.267`。
- 合并前 `git merge-tree --write-tree` 识别 62 个冲突路径（37 个内容、25 个 modify/delete），按聚合结构与 fork 定制保留方案处理；本次未推送、未发布。

更新本文时建议先刷新引用：

```bash
git fetch origin --prune
git fetch upstream refs/tags/v0.2.25:refs/tags/upstream/v0.2.25 --force
git log --oneline --right-only --cherry-pick refs/tags/upstream/v0.2.25^{}...HEAD
git diff --name-status refs/tags/upstream/v0.2.25^{}..HEAD
```

如上游 release tag 更新，先把本节顶部的 release tag 和提交替换为新的官方 release，再更新对应合并说明与验证记录。

### v0.1.183 合并后审核修复

- 令牌计数账号选择改用上下文明确跳过并发占位，不再复制包含 `sync.Once` 的网关服务实例；`go vet -tags=unit ./...` 可直接作为发布门禁。
- Responses Lite 在 HTTP 与 WebSocket 首帧、后续 `response.create` 的兼容清洗后都保持 `parallel_tool_calls: false`；缓存创建 5m/1h 明细在通用 SSE `message_delta` 解析中按上游显式值更新，包含 `0`。
- 负载调度仅在粘性会话已被确认失效时重绑新账号，容量饱和时仍保留原会话等待语义；Gin 全局测试模式仅由包级 `TestMain` 设置。

### v0.1.183 合并后审核验证

- 后端定向 unit 覆盖 Responses Lite 首帧、粘性会话失效/容量溢出、SSE 缓存明细和 Gin 模式守卫；`TZ=UTC GOCACHE=/tmp/sub2api-go-cache-v183 go vet -tags=unit ./...` 通过。

本次 `v0.1.179` 合并说明：

- 合入国产供应商自适应协议与 Composite 路由增强：DeepSeek 自适应模式优先走原生 Responses，其余国产供应商可按协议在 Responses、Chat Completions 和 Anthropic 链路间分流；Composite 补齐 Kimi、智谱、DeepSeek 的模型候选与 Codex 模型目录。
- 合入渠道定价倍率与 Anthropic Fast service tier 计费上下文，保留 fork 的缺价审计、人民币真实成本和分组长上下文开关；用量统计改为单次 `GROUPING SETS` 聚合，同时继续返回 fork 的账号成本与真实人民币成本。
- 合入 OpenAI 流内容量降载恢复：首个语义输出前暂存响应、识别空 added 事件和文本型 overloaded 信号，允许请求级同账号/换号恢复；已经产生语义输出后仅记录抑制日志，避免重复内容。保留 fork 的错误脱敏、用量回收和调度状态语义。
- 合入代理探测目标、Grok 客户端工具发现与内联图片、Channel Monitor 配额模式展示，以及管理端平台选项复用等前后端修复。
- 同步后安全审核进一步收紧可配置代理探测目标：每种解析器仅允许对应的固定可信主机，生产探测器始终拒绝私网地址及解析到私网的域名，不继承通用 URL allowlist 的宽松配置；重定向只能保持同一主机和协议，避免可信探测端点被利用为 SSRF 跳板或 HTTPS 降级入口。
- 修复国产供应商固定 Responses 协议的 `/v1/messages` 路由：不再被旧的 Responses 探测缓存标记误导回退到 Chat Completions，固定协议现在对 Chat、Messages 和 Responses 入站保持一致。
- 上游 8 个 repository/service 拆分文件继续保持删除，新增行为已迁入 fork 实际使用的聚合文件及 `*_v158.go` 扩展文件；迁移 `226_add_usage_log_effective_model_indexes_notx.sql`、`227_composite_routes_add_cn_providers.sql`、`228_channel_pricing_multipliers.sql` 与 fork 历史迁移按完整文件名并存。
- `backend/cmd/server/VERSION` 保持 fork 的 `0.1.260`，本次只同步上游 release，不执行 push、tag 或发布。

### v0.1.179 合并验证

- 合并前 `git merge-tree --write-tree` 识别 29 个冲突路径，其中 21 个内容冲突、8 个 modify/delete 冲突；拆分文件保持删除，增量行为迁入 fork 聚合模块。
- 后端 `TZ=UTC GOCACHE=/private/tmp/sub2api-go-cache go test -tags=unit -count=1 ./...` 全量通过；合并期间该套件先发现并修正用量统计 mock 仍按旧多查询结果列构造的问题。
- 前端 `vue-tsc --noEmit`、`pnpm run lint:check` 和 `pnpm run build` 通过；全量 Vitest 其余 259 个测试文件、1837 个用例通过，唯一失败是新加的 probe 场景 fixture 沿用了 quota 模式，修正 fixture 后该文件 5 个用例复测通过。仅有既有 localStorage、Browserslist 与预期 jsdom stderr 提示。
- 代理探测安全边界新增配置拒绝、生产构造器 fail-closed 和跨主机重定向回归测试；定向 `internal/config` 与 `internal/repository` unit 套件通过。
- 国产协议定向回归覆盖固定 Chat/Responses 协议相互覆盖旧探测标记的三种入站路径；修复后通过。
- 全量服务层门禁同步修正测试基础设施：Gin 全局模式只由 `TestMain` 初始化，并发国产配额探测夹具使用互斥保护，计费倍率同步仓库夹具实现当前带倍率 CAS 的接口，避免竞态、陈旧接口与进程级状态污染掩盖真实失败。
- 首个 `v0.1.261` 候选的远端 golangci-lint 发现代理探测条件可读性告警及上游单次 `GROUPING SETS` 聚合替代后遗留的未使用 endpoint-path 查询；采用 fix-forward 改写条件并删除不可达旧查询，未复用失败候选打 tag。

本次 `v0.1.178` 合并说明：

- 合入 Kimi、智谱和 DeepSeek 一等供应商支持，包括多协议路由、分组/渠道定价、余额与配额探测、管理端账号能力，以及 OpenAI 兼容请求的平台精确归一化。国产供应商的 `claude-*` 计费候选只有在管理员显式配置分组或渠道价格时才保留，避免误套 Claude 目录价。
- 合入 Channel Monitor 的 `quota` / `quota_probe` 检查模式、公开显示开关、配额快照、服务端搜索账号选择器和 60 秒失败负缓存；保留 fork 已有的监控状态通知，并由重新生成的 Wire 图注入新增 fetcher 和国产供应商余额检查服务。
- 合入渠道模型分时倍率、Codex 指纹随机种子全生命周期、OpenAI 客户端工具恢复、国产供应商原生 Anthropic 转发、OpenAI Team 联动熔断、Gemini 工具配置兼容和邀请码原子消费等修复。
- 上游 17 个 handler/service 拆分文件继续保持删除，新增行为已迁入 fork 实际使用的聚合文件。OpenAI 计费继续保留 fork 的缺价 `pricing_pending` 审计记录与禁止零成本伪结算策略，同时传递请求级 `PricingAt` 以保证跨峰谷请求定价一致。
- 上游迁移 `224_user_platform_quotas_add_cn_providers.sql`、`225_backfill_codex_fingerprint_seed.sql`、`225_channel_model_time_pricing.sql` 和 `226_channel_monitor_quota_mode.sql` 与 fork 同编号迁移并存；迁移器按完整文件名和校验和记录，不能因编号重复改名、覆盖或删除历史迁移。
- `backend/cmd/server/VERSION` 保持 fork 的 `0.1.255`，没有跟随上游源码版本回退；本次只同步上游 release，不执行 push、tag 或发布。

### v0.1.178 合并验证

- 合并前 `git merge-tree --write-tree` 识别 33 个冲突路径，其中 16 个内容冲突、17 个 modify/delete 冲突；拆分文件保持删除，增量行为迁入 fork 聚合模块。
- 已重新生成 Wire；Gin 模式 AST 守卫、Codex 指纹种子、国产供应商定价候选和 WS 跨峰谷首轮时间边界等定向后端单元测试通过。
- 后端 `TZ=UTC GOCACHE=/private/tmp/sub2api-go-build go test -tags=unit -count=1 ./...` 全量通过；前端 `vue-tsc --noEmit`、`pnpm exec vitest run --reporter=dot`（251 个测试文件、1792 个用例）、`pnpm run lint:check` 和 `pnpm run build` 全部通过。仅有既有 Browserslist 数据过期提示及测试中预期的 jsdom/intlfy stderr。
- 合并后全面审核修复：国产 Coding Plan 与 payg 配额抓取器对违反服务契约的空结果 fail-closed，避免调度 goroutine 因空指针终止；来自国产探测结果的错误摘要在写入历史或公开配额视图前复用既有密钥脱敏和长度限制。新增空结果与脱敏回归覆盖；`GOCACHE=/private/tmp/sub2api-go-build go vet -tags=unit ./...` 和允许本机 `httptest`/`miniredis` 临时端口的完整后端 unit 套件均通过。
- 后续修复：国产配额/余额探测对空、畸形、截断及缺字段 2xx 响应统一 fail-closed，失败不落无效快照、不清除低余额标记；用户监控 API 补充 `check_mode`，纯配额卡片隐藏探活指标；远程账号搜索关闭时重置结果，账号回填临时失败保留既有绑定并允许重试。
- 后续修复：移植 upstream PR #5782 的国产供应商 `chat_completions` 账号测试路由，保留 fork 原有归档账号测试门禁，并增加 DeepSeek 路由回归覆盖；`anthropic` 与 `responses` 协议继续走各自路径。

本次 `v0.1.177` 合并说明：

- 合入分组用量按日汇总及其时区迁移、重算和清理联动；管理端分组列表新增昨日成本摘要，后台启动与定时任务会同步 rollup，并使用独立锁避免多实例重复执行。
- 合入 Codex 原生 remote compaction v2：能力探测改走原生 `/responses` 流式协议并携带 session beta feature，避免依赖旧 `/responses/compact`；探测请求使用合法 UUID，并继续遵守 fork 的账号选择与调度边界。
- 合入 `x-codex-turn-state` 的请求暂存、上游转发和响应回传，同时校验账号来源，避免 failover 或跨账号请求错误复用 turn state；Codex 指纹收敛继续保持显式 opt-in。
- 合入 Grok 长上下文门禁、媒体模型路由与账号刷新偏好修复；长上下文是否启用由分组配置控制，不再被账号级旧状态误拒绝，fork 的成本、利润和计费语义继续保留。
- 上游 `usage_log_repo_trend.go` 及 5 个 OpenAI gateway 拆分文件继续保持删除，对应行为已迁入 fork 实际使用的 repository/service 聚合模块，避免重复定义和结构回退。
- 合并后审核修复：fork 聚合的 `GetAllGroupUsageSummary` 已接入分组日汇总与未发布 raw tail 查询，确保昨日成本正确返回，并实际消除旧实现对 `usage_logs` 的全表累计扫描。
- 同步前的支付恢复安全收紧与前端依赖升级已单独提交；`backend/cmd/server/VERSION` 保持 fork 的 `0.1.252`，没有跟随上游 release 回退。

### v0.1.177 合并验证

- 合并前 `git merge-tree --write-tree` 识别 17 个冲突路径，其中 11 个内容冲突、6 个 modify/delete 冲突；拆分文件保持删除，增量行为迁入 fork 聚合模块。
- 后端定向 unit 覆盖分组用量 rollup/清理、Dashboard 同步、Codex 原生 compact 探测、turn state、指纹和 Grok 长上下文门禁，相关 package 编译检查通过。
- 前端 `vue-tsc --noEmit` 通过；分组 API 与列设置定向 Vitest 共 2 个文件、8 个用例通过；`pnpm --dir frontend run build` 通过。
- 本次未执行 `go test -tags=unit -count=1 ./...` 全量后端套件：该广范围命令因执行策略未获准；已有定向测试均通过，仍将全量套件列为后续 CI 验证项。

本次 `v0.1.176` 合并说明：

- 2026-08-15 安全收紧：移除匿名 `out_trade_no` 订单状态查询及支付结果页的匿名回退，仅保留登录态订单查询和签名 resume token 恢复；同时升级前端内容净化与构建依赖，消除 DOMPurify、Mermaid、PostCSS 已知漏洞。

- 2026-08-15 支付看板的 7/30/90 天筛选改为点击后显式加载，并丢弃过期请求响应，确保快速切换时统计数据不会回写到错误的筛选范围；后端在 `days` 与全局 GET `timezone` 参数同时存在时优先采用明确的天数，避免 `timezone` 误触发默认 30 天日期范围。筛选按钮继续保留 fork 的多币种支付统计展示。

- 合入 Grok 4.6 模型/官方价格、JWT 订阅档位识别、Grok 实时配额展示与模型级限流归因，支持独立 `/x_search` 及 Chat/Responses 搜索往返，新增分组逐模型定价与可关闭的长上下文阶梯。
- 合入分组平台变更后的渠道缓存失效、Responses 探测未完成时保持 unknown、渠道定价模型名归一化，以及多实例定时备份 leader lock，避免重复执行备份。
- 上游的 `admin_group.go`、`gateway_usage_billing.go`、`openai_gateway_usage.go` 继续保持删除；缓存失效、Grok 用量和计费行为已迁入 fork 实际使用的 `admin_service.go`、`gateway_service.go`、`openai_gateway_service.go` 等聚合模块。`backend/cmd/server/VERSION` 保持 fork 的 `0.1.248`。
- 合并后审核修复：fork 聚合的管理分组 Create/Update 链路补齐 `long_context_pricing_enabled` 和 `model_pricing` 的 DTO、服务输入与实体写回；更新保持“省略不修改、空数组清空、非空替换”语义，避免前端配置被静默丢弃或新分组错误关闭长上下文阶梯定价。
- 发版候选修复：OpenAI 用量统一计费入口将 API Key 的完整分组传入定价解析器，确保分组长上下文开关与账号开关必须同时允许；不再因只传 group ID 而把已关闭的分组错误当作默认开启。

### v0.1.176 合并验证

- 合并前 `git merge-tree --write-tree` 识别 11 个冲突路径；内容冲突与 3 个 modify/delete 冲突均按 fork 聚合结构回迁处理。
- 定向后端 unit 覆盖分组平台缓存失效、搜索/音频默认价卡、Grok 与 OpenAI 网关路径，通过 `go test -tags=unit ./internal/service ./internal/handler/admin ./internal/handler -run 'Test(UpdateGroupInvalidatesChannelCacheOnPlatformChange|CalculateSearchCost|CalculateAudioCost|Grok|OpenAI)' -count=1`。
- 合并后修复覆盖管理端请求绑定，以及服务层创建、更新和清空分组模型定价的三态语义；`TZ=UTC go test -tags=unit -count=1 ./...` 通过。
- 额外覆盖“分组关闭、账号开启”不能应用长上下文阶梯的计费组合语义。

本次 `v0.1.175` 合并说明：

- 合入 Codex OAuth 指纹收敛、API Key 有限值/过期天数校验、上游嵌套 usage 解析、空 `response.completed` failover、可见输出 TTFT、图像上游读取中断分类、备份分卷上传/下载和相关管理端展示；发版前补齐 pool 认证错误 failover 与 WS 最终图片可见输出口径。
- 上游新增的 8 个 OpenAI gateway/setting 拆分文件继续保持删除；行为迁入 fork 实际使用的聚合和 `*_v158.go` 实现，避免重复定义或结构回退。
- fork 继续保留 Responses Lite、字符串 function arguments、图片归档与首图耗时、逐 turn WS 计费、账号成本、归档、Web 创作台和发布约束；`backend/cmd/server/VERSION` 保持 `0.1.248`。

### v0.1.175 合并验证

- 合并前 `git merge-tree --write-tree` 识别 15 个冲突路径；内容冲突与 8 个 modify/delete 冲突均按 fork 聚合结构回迁处理。
- 定向后端 unit 覆盖 API Key、OpenAI 空终态与图片流、备份、响应模型计费，通过 `go test -tags=unit ./internal/service ./internal/handler -run 'Test(OpenAIResponsesEmptyCompleted|OpenAIImages|APIKey|BackupService|GatewayServiceRecordUsage_ResponseModel)' -count=1`。

本次 `v0.1.173` 合并说明：

- 合入上游 Channel Monitor V2 的迁移、聚合、隐私默认值、缓存和前端管理/用户视图；fork 保留既有渠道监控聚合服务、通知和运行时设置注入，并继续由聚合模块承载重复的上游拆分实现。
- 合入 Grok 媒体与音频接口、视频异步任务语义、官方图片 URL 兼容、搜索调用计数与计费、默认 Base URL 模式及模型映射修复；fork 继续保留图片归档、生图历史、WS 逐轮计费和现有调度/计费链路。
- 合入注册邮箱域名配额公开设置、Grok OAuth/CLI Identity、OpenAI Agent Identity、路由提示、Gemini 图片实际输出计费和上游兼容性修复；`backend/cmd/server/VERSION` 保持 `0.1.243`，未跟随 release 源码中的版本回退。
- 上游新增的 16 个 handler/service 拆分文件继续保持删除，相关行为迁回 fork 聚合文件；签到、运营中心、人民币成本、账号归档、Web 创作台、Responses Lite、图片/WS 计费和发布约束继续保留。

### v0.1.173 合并验证

- 合并前使用 `git merge-tree --write-tree` 预检，实际处理 45 个冲突路径；16 个 modify/delete 冲突继续保持 fork 拆分文件删除，Wire、Ent 和相关聚合实现按 fork 结构重新生成或校验。
- 后端 `TZ=UTC go test -tags=unit -count=1 ./...` 全量通过，`go vet -tags=unit ./...` 通过；设置公开注入 schema、Grok 视频/配额探测、调度阈值、强制计费 request ID 和 Gin 全局状态均有回归覆盖。
- 前端 `pnpm typecheck`、`pnpm exec vitest run --reporter=dot`（243 个测试文件、1698 个用例）和 `pnpm build` 全部通过；构建产物正常生成到 `backend/internal/web/dist`。
- `git diff --check`、冲突标记和未合并索引检查在提交前再次执行；本次未执行 push，版本源继续保持 `0.1.243`。

## 2026-08-24 审查修复与 fork 增量

本轮基于 `7a29b8076bc09f3b1c0d3ee32bd450088d4d590f` 对 `main` 相较 `origin/main` 的 fork 新增功能做了收口，以下行为属于当前 fork 运行边界，同步上游时必须保留：

- 支付退款将本地请求幂等键、供应商退款单号和权益扣减 lineage 分开持久化；网关结果未知时，Stripe/Airwallex/微信支付只按订单归属、尝试标识和金额做确定性查询，绝不把本地 `rf_*` 当成供应商资源 ID，也不回退到“最近一笔退款”。
- 退款尝试的权益扣减与 `REFUND_ATTEMPT` 审计通过事务 client 原子提交；COMMIT 回执不确定时订单保持 `REFUNDING` 并进入人工核验，不能恢复成可重试状态。`REFUND_ATTEMPT`/`REFUND_PENDING` 显式保存管理员是否要求扣回权益、扣减类型和实际扣减量（包括零），pending 确认不得把 `deduct_balance=false` 改成扣余额/订阅，也不得按确认时的新余额重新计算。缺失或损坏的旧审计使用未知三态：仍可只读查询供应商，但禁止自动扣减、补偿和最终落单。
- 退款失败重试只继承已成功退款水位；无 lineage 的旧 `REFUND_ROLLBACK_FAILED` 按不可变审计行 ID 生成稳定 lineage，恢复后不能被另一笔同额退款再次复用。网关明确失败时，当前扣减或继承的历史扣减都与订单失败状态及 `REFUND_ROLLBACK_RECOVERED` 标记在同一事务补偿；本次供应商尝试键保持已消费，下一次 `REFUND_FAILED` 重试必须使用新键。余额补偿使用纯余额调整，不增加 `total_recharged`，订阅补偿在提交后才失效缓存。确认和补偿复用实际扣减金额/订阅天数，近到期订阅撤销会按原订阅恢复。管理端批量生图提交使用数据库唯一幂等约束，冲突请求只有在请求哈希一致时复用原任务，失败或取消产物也进入统一生命周期清理。
- 批量生图只接受受管的内联图片引用，拒绝公开 `file_uri`；供应商轮询失败计数持久化并饱和在快速重试上限，临时故障随后转入低频对账且继续保留任务和资金 hold，只有明确的鉴权、权限、资源不存在，或任务绑定的账号/凭据/provider 配置已确定不可用时才终止任务并走幂等释放；账号仓储瞬时读取错误仍保持可重试。失败、取消和已完成结果都带过期时间并可清理；清理失败/取消任务只写 `output_deleted_at`，不覆盖业务终态，以便账务释放失败后继续重试。非事务迁移 `231_batch_image_idempotency_unique_notx.sql` 执行前会删除同名无效索引，支持 `CREATE INDEX CONCURRENTLY` 中断后的可靠重试。
- 账号归档独立于上游状态，影子账号继承母账号的有效归档状态；归档账号不再触发上游用量/刷新/调度写操作，缺失、已软删除或已归档母账号的影子账号更新和调度均 fail-closed，历史成本账本仍保留。OpenAI 配额请求在真正出站前重新读取账号并再次解析影子母账号，归档/删除竞态不能借已缓存 token 访问上游；账号批量更新预加载目标并把普通缺失 ID 逐项报告为失败，OpenAI 设置与探测开关等特殊更新在任何目标缺失时保持全批次不写入；账号列表、批量母账号校验和调度快照的母账号/影子状态都按 PostgreSQL 参数上限分批加载，禁止逐账号 N+1 查询。用量来源标记不会把无日志的被动快照误报为 active。
- 运维并发与可用统计统一使用有效归档状态，母账号归档后的影子账号不再占用容量或进入可用账号统计；运营中心各异步 loader 以独立请求 token 清理 loading 状态，旧请求完成不会遗留卡死 spinner。
- Bark 通知 URL 强制 HTTPS、可信主机和重定向同源校验，并阻断私网解析；通知测试/发送和邮件群发错误在服务端限长脱敏，运营 CSV 对表格公式注入做中和，敏感通知写入口要求 step-up 认证。
- 签到状态快照在余额事务提交前读取，签到规则历史通过锁定读取与写入避免并发丢版本；运营分析按服务端签到时区计算资格、日期和预算，浏览器时区只作为观察性元数据。账号成本变更后的 Dashboard 快照以成本聚合 coverage 水位为终点，不以墙上当前时间制造未覆盖窗口。
- 生图历史持久化受管对象键而不是短期签名 URL，管理端读取历史时按配置前缀校验并重新签名，旧 URL 过期不影响历史展示；存储绑定只包含 endpoint、region、bucket、prefix 和寻址模式等稳定命名空间，轮换凭据或公开 URL 不会隐藏历史任务，切换桶或前缀仍会隔离旧对象。迁移 `232_image_task_history_object_keys.sql` 将空值规范为 JSON `[]`。
- 前端运营中心丢弃过期范围请求；创作台按任务保存的 API Key 恢复轮询，不回退到另一把 Key；订单固定手续费在费率为零时仍展示。发布候选校验要求提交可从默认分支到达，并覆盖默认分支与旁支场景。

### 本轮验证

- 已通过 `TZ=UTC GOCACHE=/private/tmp/sub2api-go-build go test -tags=unit -count=1 ./...`（全部后端包）、`go vet`、批量生图/退款/图像历史/签到/成本覆盖/设置并发/归档保护/通知脱敏等定向回归，以及 `/bin/sh tools/test_verify_release_candidate.sh`；`git diff --check` 通过。
- 前端 `pnpm exec vitest run --reporter=dot`（260 个测试文件、1845 个用例）、`pnpm exec vue-tsc --noEmit`、`pnpm run lint:check` 和 `pnpm run build` 全部通过，构建产物正常生成到 `backend/internal/web/dist`。
- 供应商退款查询额外覆盖 Stripe/Airwallex/微信支付的尝试标识、金额精确匹配、歧义拒绝和 WeChat 退款单号长度限制。

## 2026-08-10 上游同步后全面审核修复

- OAuth 首次注册与密码/邮箱注册统一经过邮箱别名防护和非白名单域名限额的原子写入守卫；后续同步任何 OAuth 注册入口时，不能绕过 `validateRegistrationEmailQuota` 与 `createUserWithRegistrationEmailGuard`。
- 2026-08-11 审核修复：已绑定或既有邮箱的 OAuth 登录不再执行“新用户注册”域名策略；只有实际创建用户时才走同一原子限额写入守卫，避免策略变更将存量用户锁在登录之外。
- Grok 异步视频创建在把上游 request ID 返回给客户端前，将账号归属、模型、分辨率、时长和创建时间持久化到 PostgreSQL `grok_video_tasks`；Redis 只作加速和旧任务兼容回退。状态查询和内容下载会直接按该表绑定的创建账号路由，缓存淘汰、重启或跨实例不能改选其他账号；绑定账号暂不可用时返回可重试的 503，不伪装为 404。一次性 billing claim 同样以该表为事实源，简易模式也只有 usage log 最终落库或命中去重后才写入 billed 终态；双写失败会释放 claim 供后续轮询重试。任务快照按 30 天机会性清理，长期审计仍以 `usage_logs` 为准。
- Grok 默认 Base URL 模式改为进程内短期缓存，并在后台设置写入后立即刷新；请求热路径不再逐次查询 `settings`。后台设置 PUT 已完整支持 `registration_email_domain_quota_enabled`，缺省字段继续沿用局部更新的保留语义。
- 2026-08-11 审核修复：Grok Free 额度软门禁必须使用正缓存 TTL；后台刷新有 5 秒硬超时，陈旧但已确认超限的缓存会在刷新期间继续阻断，未确认或低于阈值的账号保持 fail-open。
- 2026-08-11 审核修复：Channel Monitor V2 的错误分类表按 `user_id` 同时保存全局（0）与用户维度；用户排名只按自己的 ignored category 精确调整，不再按全局错误比例估算。迁移会清空错误分类派生表并把水位回拨至最长 90 天保留窗口，由既有有界聚合重建，部署后必须观察水位和 PostgreSQL I/O。
- 2026-08-11：Channel Monitor V2 的“错误原因”仅管理员可见；普通用户页面移除页签、用户路由不注册该接口，handler 也拒绝非管理员直连，避免暴露上游错误分类与原始错误信息。
- 2026-08-13 发版前修复：OpenAI API Key passthrough 的 pool 模式恢复按 `pool_mode_retry_status_codes` 对 401/403 执行同账号重试后再切换账号；显式空列表仍关闭该行为，普通 API Key 和非 pool 账号继续保持原错误透传语义。
- 2026-08-13 发版前修复：WS v2 direct passthrough 将最终图片输出事件纳入 `first_token_ms` 的可见输出口径，同时保留 `image_first_output_ms` 的首图口径；partial image 只记录首图，不提前伪造普通首 token。相关高重复 handler/relay 回归与全量后端单测已通过。
- 2026-08-13 发版前全量 CI 修复：原生与 passthrough Responses 统一只在真实文本、工具参数或最终图片输出时记录 `first_token_ms`，仅含 usage 的终态不再被误记为可见输出；上游确定性 400 在原生与兼容路径均保留 400 和真实错误类型/信息，避免下游按 502 放大重试。
- 2026-08-13 发版前全量 CI 修复：旧调度入口在无可用账号时补齐与高级调度一致的候选池和过滤原因诊断；OpenAI 响应模型计费复用“只采纳可识别且不高于请求模型成本”的公共保护，配置缺失的账号调度阈值按正常 TTL 缓存默认值。service 测试的 Gin 模式统一由包级 `TestMain` 设置，避免并行测试修改全局状态。

### 本次验证

- 已重新生成 Wire；`TZ=UTC go test -tags=unit -count=1 ./...`、`TZ=UTC go vet -tags=unit ./...` 和 `git diff --check` 通过；发版前额外覆盖确定性 400、可见输出 TTFT、旧调度诊断、响应模型计费、调度阈值缓存与 Gin 全局状态回归。
- 二次审修复回归：无 Redis 缓存、同组多账号时仍只选择持久化绑定账号；任务账号不可用保持 503；简易模式 usage log 的批处理与同步兜底均失败时返回错误以释放 claim。`service`、`handler` 完整单元测试、相应 `-race` 用例及 PostgreSQL/Redis 迁移幂等 schema 集成测试均通过。

本次 `v0.1.172` 合并说明：

- 合入上游 OAuth 账号接管安全修复、Responses 到 Anthropic 无效块清理、工具 Schema `type: null` 归一化、Grok 405 failover、代理拨号超时、运营日志退避和 Gemini 3.6 等兼容性修复。
- OpenAI、Anthropic、HTTP 与 WebSocket 转发链路新增上游响应模型观测；用量日志持久化 `upstream_response_model` 与 mismatch 标记，管理端筛选、趋势、模型/分组统计和快照缓存同步接入。fork 继续使用聚合 repository/service 文件承载上游拆分实现，并保留图片计费、首图耗时、逐 turn WS 计费和高级调度字段。
- Codex 出站身份采用上游默认 TUI originator；容量降载的 `error -> response.failed` 序列可在首个真实输出前安全 failover，输出开始后仅改写下游错误码以允许客户端退避重试，不改变监控和账号状态判定使用的原始错误。
- 订阅日额度窗口改为本地时区自然日零点，周/月周期窗口仍使用实际重置时刻；腾讯验证码新增中国站/国际站区域并同步公开设置、服务端 endpoint 与 CSP。fork 的批量周额度重置继续复用同一原子窗口接口。
- 上游新增的 20 个 handler/repository/gateway/setting 拆分文件继续保持删除，增量移植回 fork 聚合模块；`backend/cmd/server/VERSION` 保持 `0.1.241`，未跟随上游源码中的 `0.1.171` 降级。
- 合并后全面审核发现 fork 聚合 `usage_log_repo.go` 已接收 `upstream_model_mismatch`，但列表、汇总、趋势、模型、分组和 endpoint SQL 未追加该条件，导致管理端筛选静默返回未过滤数据。现已统一接入三态查询条件；筛选启用时强制精确总数，并使用字面量 `IS TRUE` / `IS FALSE` 保持 migration 195 部分索引可用。

### v0.1.172 合并验证

- 合并前使用 `git merge-tree --write-tree` 预检，实际处理 40 个冲突路径；20 个 modify/delete 冲突继续保持 fork 拆分文件删除，Ent 与 Wire 已按合并后的 schema/依赖重新生成。
- 后端 `TZ=UTC go test -tags=unit -count=1 ./...`、`TZ=UTC go vet -tags=unit ./...` 全量通过，`golangci-lint v2.9.0` 为 `0 issues`；PostgreSQL 集成用例 `TestUsageLog_UpstreamModelMismatchFilterAndPartialIndex` 验证筛选结果正确且命中部分索引。其余定向回归覆盖上游响应模型记录、工具 Schema、容量降载、Grok 视频 task ID、订阅额度重置、腾讯验证码区域和 fork 用量日志图片字段。
- 前端 `pnpm typecheck`、`pnpm lint`、`pnpm exec vitest run`（232 个测试文件、1648 个用例）和 `pnpm build` 全部通过；管理端用量导出继续保持 fork 的安全 CSV 方案，没有恢复上游 XLSX 依赖。

## 2026-08-05 Fork 定制：个人设置绑定 GitHub/Google OAuth

- 个人设置的登录方式绑定新增 GitHub、Google 两项；仅在对应 OAuth 配置启用时展示绑定操作，并复用现有身份摘要、解绑资格判断、品牌图标和 OAuth 绑定入口。
- 后端为 GitHub/Google 增加 `/auth/oauth/{provider}/bind/start` 入口，沿用现有 state、pending browser session、签名绑定目标 cookie 和 pending OAuth exchange；OAuth 回调只创建绑定当前用户的 pending session，不把 OAuth token 覆盖当前登录会话。
- 用户绑定成功后，pending exchange 将第三方身份写入当前用户的 `auth_identity`，前端提示绑定成功并返回原个人设置路径；绑定流程不会采纳第三方头像或昵称覆盖现有资料。
- OAuth 回调在 Provider 拒绝、参数缺失或其它失败重定向前清理 Email OAuth、pending session 和 browser session Cookie；登出流程也统一清理 Email OAuth 状态，避免旧绑定上下文残留。
- 个人资料 API 补充 GitHub/Google 的 `auth_bindings`、`identity_bindings` 和 bound 字段；中英文 Profile 文案与回归测试同步更新。该能力属于 fork 定制，后续同步上游时需保留绑定入口及当前会话不切换语义。

### 本次验证

- 后端 `go test ./internal/service ./internal/handler ./internal/server/routes -count=1` 通过。
- 前端 `pnpm typecheck`、OAuth/Profile 定向 Vitest（4 个文件、26 个用例）和 `pnpm build` 通过；`git diff --check` 通过。

## 2026-08-05 Fork 定制：账号倍率探测局部更新

- 管理端账号列表点击上游倍率探测后，沿用后端返回的 `synced_rate_multiplier` 直接更新当前账号行的倍率和探测快照，不再重新加载整个账号列表；批量探测同样逐行合并，避免列表闪烁并保留当前分页、筛选和滚动位置。
- 前端回归覆盖探测成功后的倍率局部更新与列表接口调用次数；后续同步上游时需保留该局部更新行为。

## 2026-08-05 全面审核修复

- `REFUND_PENDING` 订单不再允许通过普通退款接口或并发陈旧计划再次发起网关退款，必须走 pending 状态查询确认；新增 pending 重入回归测试，保留当前 pending 金额展示与确认后的累计落账语义。
- 2026-08-11 审核修复：退款在出站调用前强制持久化稳定的 provider refund ID；只有远端调用已发出后发生网络超时、空响应或未知状态等结果不确定场景才转为 `REFUND_PENDING` 并复用该 ID 查询/人工核验。支付实例缺失、商户快照不匹配等调用前错误，以及 provider 明确返回的失败状态，均按确定失败回滚扣减并恢复/标记订单，避免无远端退款的订单被卡入 pending。订单终态更新均按 `REFUNDING` 状态 CAS，陈旧失败回调不能覆盖已成功的退款。
- 阿里云验证码脚本在 load 事件后初始化函数未就绪时会清理失败脚本并允许下一次验证重建；OAuth token 校验失败时保留当前标签页的 pending 注册会话，跨标签页失效通知仍正常发送。
- API contract fixture 同步 GitHub/Google 身份绑定字段，后端普通测试、`unit` 全量测试和前端全量门禁覆盖本次修复。

本次 `v0.1.171` 合并说明：

- 管理端退款接口发生破坏性变更：余额不足等需要管理员确认的场景不再自动按可用余额部分扣减，改为返回 `require_force`，管理端必须在明确确认后带 `force=true` 重试；订单页保持 fork 的 TOTP step-up、订阅天数抵扣和退款预览流程，并将该响应呈现为可继续操作的警告。
- 新增腾讯验证码与阿里云验证码配置、服务端校验和前端挑战组件；设置页以单选方式保证 Turnstile、腾讯、阿里云至多一家启用，示例 CSP 放行对应脚本/样式/资源域名。已有 Turnstile 和 OIDC 配置保持兼容。
- Codex 出站身份改为按客户端家族保留指纹、自动同步官方客户端版本，并由后台定时任务刷新版本缓存；上游 `server_is_overloaded` / `slow_down` 降载事件可在同一账号重试，同时不会把账号错误地临时封禁。OpenAI 与通用网关在计费失败时落一条 `ActualCost=0` 的用量记录，避免请求成功但计费失败时完全丢失审计记录。
- OAuth token refresh 改用共享协调器，减少并发 401 触发的重复刷新；用量排名查询补齐用户名字段。上游新增的拆分实现继续迁回 fork 的聚合 handler/service 文件，避免与 fork 既有结构重复。
- fork 的签到、运营中心、人民币成本、账号归档、Web 创作台、生图管理、Responses Lite、OpenAI 高级调度、图片/WS 计费、内容审核代理及发布约束均保留；`backend/cmd/server/VERSION` 不跟随上游 release 降级。
- 合并后全面审核修复：pending 二次部分退款在确认成功时按“历史已确认金额 + 本次 pending 金额”累计，并在 `REFUND_PENDING`/`REFUND_SUCCESS` 审计详情记录前序与累计金额；阿里云验证码脚本加载失败会移除失败脚本并允许重试；前端 OAuth token refresh 的同页共享 promise 改为按用户与 refresh token 会话隔离。

### v0.1.171 合并验证

- 合并前使用 `git merge-tree --write-tree` 预检，实际处理 29 个冲突路径；其中上游拆分文件继续保持删除，行为已移植到 fork 聚合模块。Wire 已使用 `GOPROXY=https://goproxy.cn,direct go generate ./cmd/server` 重新生成。
- 后端 `go test ./...`、`TZ=UTC go test -tags=unit ./...`、`go vet ./internal/... ./cmd/server` 和 `go test ./cmd/server` 通过；验证码 SDK 依赖下载曾受默认 proxy 超时影响，切换到可用 Go proxy 后完成验证。
- 前端 `pnpm typecheck`、`pnpm lint:check`、`pnpm test:run`（229 个测试文件、1616 个用例）和 `pnpm build` 通过。
- `git diff --check` 和冲突标记检查在提交前再次执行；fork 版本源保持 `0.1.239`，没有合入 v0.1.171 标签之后的上游 main 提交。
- 合并后修复复核：后端 `go test ./...`、`go test -tags=unit ./internal/service`、`go vet ./...` 通过；前端 `pnpm run lint:check`、`pnpm run typecheck`、`pnpm run test:run`（229 个测试文件、1618 个用例）和 `pnpm run build` 通过；`git diff --check` 通过。

本次 `v0.1.170` 合并说明：

- 分组新增按 token 请求生效的利润控制、最低利润率和安全缓冲；HTTP、WebSocket、旧调度器、负载感知、混合路由、粘性会话与 failover 统一携带同一 pricing 时刻和利润门，抢槽后会用最新账号快照终检。fork 的人民币定价、每美元成本、超频层、Responses Lite、生图意图隔离和完整调度语义继续保留，API Key 鉴权快照升至 v19。
- API Key 上游计费探测扩展到多个平台，并可选择把上游声明倍率同步回账号；探测开关、同步开关和手工倍率采用原子更新与所有权冲突校验，普通编辑、批量更新、复制、CRS 同步和身份变更不会泄漏或覆盖服务受管状态。账号编辑弹窗将倍率同步开关放在成本字段下方的独立整行，避免说明文字挤压计费倍率字段列。
- Anthropic 流式响应在缺失终态或读取中断时保留已观察到的 input/output/cache token，并继续交给 usage 记录链路，避免上游已计量而本地整次漏记；failover 错误仍保持无部分结果，防止成功重试后双重计费。
- 新增简洁首页预设、按当前筛选条件全选账号和批量删除并发限制；管理端分组利润控制、账号倍率同步、内容审核代理和支付方式布局同步更新，同时保留 fork 的账号归档、生图历史/任务、运营中心和定制导航。
- 内容审核支持指定代理出站；SMTP 正式发送与测试连接复用统一建连路径；OpenAI/Codex 同步流式 429 语义、陈旧 compaction 恢复、OAuth Responses namespace 工具保留、WebSocket relay 生命周期和工具输出图片桥接修复。
- WebSocket 用量提交保持单次 mandatory 语义，避免冲突合并把新旧提交路径串联后重复记账；v2 passthrough 恢复逐 turn 的 `BeforeTurn` 回调，使长连接在峰谷、倍率和余额变化后重新执行利润与计费资格复核，终态事件先写客户端再执行可能同步阻塞的计费回调。
- Grok 同步 pool mode 冷却绕过、billing ping SSE 过滤和缓冲限制；图片任务 offload 严格解码 data URL；订阅月度窗口按套餐周期对齐，安全审计新增窄范围同步阻断模式，模型广场与支付组件吸收上游 UI 修复。
- 17 个上游拆分文件继续保持删除，相关增量移植回 fork 的聚合 handler/service 文件；没有恢复会与 fork 目录结构重复的拆分实现。

### v0.1.170 合并验证

- 合并前以 `git merge-tree` 预检，实际 merge 共确认 54 个冲突路径，其中 17 个为上游拆分文件的 modify/delete 冲突；拆分文件保持删除，行为迁入 fork 聚合模块。
- 后端已执行 `go generate ./cmd/server`；`TZ=UTC go test -tags=unit -count=1 ./...` 全量通过，`go vet -tags=unit ./...` 通过。定向回归覆盖分组利润控制、OpenAI 利润门、上游倍率同步、流式部分用量、紧凑首页、账号复制受管状态、WebSocket 单次记账与逐 turn 计费复核。
- 前端 `pnpm typecheck`、`pnpm lint:check`、`pnpm build` 均通过；`pnpm test:run` 共 `221` 个测试文件、`1544` 个用例全部通过。
- `git diff --check` 通过，工作树未检出冲突标记；所有冲突路径在提交前统一加入索引并再次确认无 unmerged entry。
- `backend/cmd/server/VERSION` 保持 `0.1.237`，本次只合并 `refs/tags/upstream/v0.1.170^{}`，没有合入标签之后的 VERSION 同步提交。

本次 `v0.1.169` 合并说明：

- 合入 GHSA-vrxq-qm4h-6hgg 上游 URL 路径片段安全修复：官方确认 `v0.1.135` 至 `v0.1.168` 受影响，要求尽快升级至 `v0.1.169`。Responses 子路径和 Gemini 模型名在拼接上游 URL 前使用闭集允许清单校验，非法路径在入口拒绝，构造层继续 fail-closed。上游拆分文件 `openai_gateway_request_body.go` 保持删除，对应实现迁入 fork 聚合 `openai_gateway_service.go`。
- OpenAI 代理断流熔断改为调度偏好：正常选择仍优先避开隔离代理，只有本次请求中具备模型、能力、配额和传输资格的候选确实被代理隔离挡住时，才带上下文标记重试一次；审计后已将原先的全局隔离计数收窄为请求级候选观察，避免其他分组或不合格账号触发重复调度与误导告警。同一代理 3 秒内的并发断流折叠为一次失败事件，并支持 `gateway.openai_proxy_stream_circuit.disabled` 紧急关闭。fork 的超频层、每美元成本、高级/实验调度、粘性和平台感知资格判断保持不变。
- Anthropic `count_tokens` 在转发前同时剥离 `max_tokens` 等生成参数；上游拆分 `gateway_count_tokens.go` 保持删除，修复迁入 `gateway_service.go`。
- SMTP 发送改用标准 MIME 构造，补齐合法地址解析、编码主题、Date、Message-ID 与 quoted-printable；同时保留 fork 的安全自定义 Header，邮件群发继续发送 `List-Unsubscribe` 与一键退订头。
- GoReleaser 镜像上下文带入 `backend/resources`，避免发布二进制和镜像缺少定价兜底资源；Compose 默认加入 `no-new-privileges:true`。自行维护 `docker-compose.yml` 的部署需同步该 `security_opt`，本次其余变更无破坏性。fork 继续只发布 `linux/amd64` GHCR 镜像，不恢复 DockerHub、多架构、Apple Container 或 `.goreleaser.simple.yaml`。
- 同步 GPT-5.6 Luna/Terra 和 GLM-5.2 定价、组合模型渠道展示、Qwen3Guard 辅助字段、Claude auto classifier、不可调度账号跳过 Token 刷新、标准清理日志等级及 Passkey 部署提示。
- 订阅套餐长标题改为可换行且保留完整 title，到期时间按本地日历与不足 24 小时的时分显示；继续保留 fork 的人民币默认币种、升级抵扣、手续费和日/周/月订阅额度及批量周额度重置。
- 冲突解决继续使用 fork 聚合模块承载上游拆分文件语义；签到、运营中心、人民币成本、账号归档、Web 创作台、生图管理、Agent Identity、Responses Lite、首图 TTFT 和逐轮图片计费关键入口均未删除。

### v0.1.169 合并验证

- 合并前以 `git merge-tree` 预检，实际 merge 与预检一致，共 12 个冲突路径；冲突标记、未合并索引和空白错误均在提交前清零。
- 后端通过 `TZ=UTC go test -tags=unit -count=1 ./...`、`TZ=UTC go vet -tags=unit ./...` 及 `TZ=UTC go test -race -failfast -tags=unit -count=1 ./internal/service`；代理断流、调度 fail-open、URL 校验、SMTP 和 `count_tokens` 另以定向 race 测试复核。
- 前端通过 `pnpm typecheck`、`pnpm lint:check`、`pnpm test:run`（216 个测试文件、1495 个测试）和 `pnpm build`。
- 部署与发布脚本通过 Compose `no-new-privileges`、Docker runtime resources、Caddy 缓存/SSE 和 release tag 验证；runtime resources 门禁按实际 Docker build 逐项要求 `backend/resources`，兼容 fork 单一 `linux/amd64` 构建且不恢复 `.goreleaser.simple.yaml`。
- 当前环境未安装 `goreleaser`，未执行本地 `goreleaser check`；`.goreleaser.yaml` 的单架构资源注入由上述脚本门禁覆盖。

## 2026-07-29 全项目审核修复

- 支付管理写操作（配置、取消/补单、退款、套餐和服务商实例）纳入现有 step-up 2FA 门控；支付读取保持 admin auth + 审计语义，公开订单恢复查询接入 fork 面板公开 IP 限流。前端订单、套餐和支付服务商管理复用统一的 15 分钟 TOTP 挑战与管理 API Key 拒绝提示。
- Release 增加严格且兼容 Docker 的 tag 格式、annotated tag 类型、非空发布说明、tag 版本与目标提交 `backend/cmd/server/VERSION` 一致性、默认分支祖先关系以及精确 SHA 的 CI/Security Scan 成功校验；手动 tag 输入统一通过环境变量传入 shell，发布与前端构建固定检出同一已验证 SHA，发布前再次确认 annotated tag 未被移动。版本必须在打 tag 前提交，Release 不生成 VERSION 产物，也不在发布后反向改写默认分支。
- 2026-08-11 审核修复：新增 `tools/verify_release_candidate.sh`，在创建 annotated tag 前按候选提交的精确 SHA 校验 `backend-ci.yml` 与 `security-scan.yml` 已成功，并验证 VERSION 与目标 tag 一致；不可再将“先打 tag、后发现检查失败”作为正常发布路径。
- 管理端用量导出从存在已知高危漏洞的 `xlsx` 依赖改为带公式注入防护的 UTF-8 CSV，并清理失效安全例外；例外检查器兼容 Python 3.9，要求原因、缓解、责任人和到期日，并拒绝过期或已不匹配当前审计的条目。DOMPurify、Mermaid、UUID、YAML 同步固定到已修复版本，生产依赖审计最终为低/中/高/严重漏洞全部 0。
- 分组、代理、兑换码和旧 dashboard realtime 的未实现统计接口不再返回伪造的全零或 100% 成功数据，改为稳定的 `501 / STATS_NOT_IMPLEMENTED`；前端移除未使用的伪统计客户端声明。后续实现真实聚合前不得恢复成功响应。
- standalone Compose 示例补齐外部 PostgreSQL/Redis 必填变量；迁移文档统一为不可变、forward-only 和补偿迁移/备份恢复语义。并发测试在 `TestMain` 一次性设置 Gin 全局模式，AST 回归测试禁止 service 包中的并行测试再次修改该进程级状态；异步 dashboard 测试桩改用原子计数，恢复批量账号负载集成断言。账号管理的大型交互弹窗改为按需加载，主视图生产 chunk 从约 678 KB 降至约 158 KB。
- pnpm 9/11 的 overrides 保持同源一致，CI、Security Scan、Docker 和 Release 的 frozen install 使用同一安全锁文件；Docker 多阶段构建固定在原生 `BUILDPLATFORM` 执行 Node/Go 工具，再按 `TARGETOS/TARGETARCH` 交叉编译，避免 Apple Silicon 构建 `linux/amd64` 时在 QEMU 下触发 esbuild Go runtime 崩溃。

本次 `v0.1.168` 合并说明：

- 新增官方 Passkey/WebAuthn 登录：部署配置继续作为安全边界，后台可控制运行时开关并展示 RP ID/origins 状态；登录、session、审计方法、迁移、Redis challenge store、用户 Profile 与管理设置均已接入。fork 的密码/OAuth/TOTP 审计方法和 step-up 支付门控保持不变。
- 新增模型广场公开页、可选登录要求、说明文案、渠道分组与定价展示；路由使用 optional JWT，同时保留 fork 的 `/unsupported`、可用渠道、Web Console、签到和运营中心入口。管理设置中的 Web Console 与模型广场保持两个独立配置卡。
- 用户和 API Key 管理写路径改为显式列掩码，余额调整使用原子接口，避免并发计费、批量限额或状态更新被旧快照覆盖；API Key 编辑继续使用 fork 的分组/订阅绑定解析，名称在创建和编辑时均按原值存储，由前端文本插值负责安全渲染，避免实体显示和重复编码。订阅 ID 仅随绑定字段更新，不会在编辑其他列时被旧快照覆盖。
- Codex models 保留 fork `TryCodexModels` fallback、限额后切号和错误隐藏，并吸收上游 API Key manifest normalization/ETag；Claude OAuth 在 system prompt 转入 messages 时保留客户端最后一个 `cache_control` 断点及 TTL。
- Live observer 同时保留 fork 拨号重试期间续租、租约丢失终结和创建失败补偿关闭，并吸收上游 store 抖动有限重试、claim 错误到期兜底 finalize；终态写入以 usage log 持久层唯一约束实现跨实例幂等，不再依赖 Redis closed 标记作为唯一落库机会，Redis 恢复后有限重试 closed 标记与租约释放。
- Kimi K3、Claude 5 状态别名、Antigravity/Gemini/OpenAI 兼容、Prompt Audit 配置与 JWT 安全依赖更新已同步；安全审计 ConfigManager 使用运行时配置，Wire 已重新生成。
- 9 个上游拆分文件的增量已移植回 fork 的 `setting_handler.go`、`setting_service.go`、`admin_service.go` 和 `gateway_service.go` 后继续删除；签到、运营中心、人民币成本、账号归档、Web 创作台、生图管理、备份恢复及 `linux/amd64 + GHCR` 发布约束均保留。

### v0.1.168 合并验证

- `merge-tree` 预检和实际合并共确认 29 个冲突路径，其中 9 个为上游拆分文件的 modify/delete 冲突；解决后无未合并路径、无冲突标记，9 个拆分文件保持删除。
- 后端 `TZ=UTC go test -tags=unit -count=1 ./...`、`TZ=UTC go vet -tags=unit ./...` 与 `TZ=UTC go test -race -tags=unit -count=1 ./internal/service` 通过；定向覆盖 Passkey、模型广场、设置聚合、用户/API Key 按列更新和名称重复编辑、原子余额、Codex manifest、Claude cache breakpoint 和 Live 生命周期。
- 前端 `pnpm test:run` 通过 213 个测试文件、1470 个测试；`pnpm typecheck`、`pnpm lint:check` 和 `pnpm build` 均通过。新增模型广场产物正常生成，AccountsView 主 chunk 约 158 kB。
- `go run -mod=mod github.com/google/wire/cmd/wire` 成功重新生成 `wire_gen.go`；补齐 Wire 运行所需的 `github.com/google/subcommands` 校验和后，`cmd/server` unit 通过。
- Release tag 校验脚本覆盖有效 annotated tag，并拒绝轻量 tag、Docker 不兼容的 build metadata、提交版本不一致、空发布说明和非默认分支祖先；`actionlint v1.7.12` 对 Backend CI 与 Release workflow 校验通过。
- `backend/cmd/server/VERSION` 保持 `0.1.232`，本次只合并 `refs/tags/upstream/v0.1.168^{}`，没有合入标签之后的 2 个 `upstream/main` 提交。

本次 `v0.1.166` 合并说明：

- 新增可由后台配置的面板 API 限流：认证接口按用户、公开接口按安全解析后的真实客户端 IP 区分，继续保留 fork 的自定义 key、Redis 异常 fail-open 和 Retry-After 行为；登录、管理、支付和用户高频入口均接入对应限流等级，签到入口原有限流不被替换。
- 系统设置 PUT 改为识别请求中实际出现的 JSON 字段，未提交字段保持存量值；上游拆分 handler/service 语义已移植回 fork 聚合文件，并在更新后刷新运行时设置缓存，没有恢复已删除的拆分模块。
- OpenAI/Codex 吸收跨账号故障转移 reasoning 清理、WebSocket 每轮请求/上游模型追踪、最终上游模型统计和 Antigravity 兼容加固；fork 继续保留每轮图片计费、首图耗时、完整 `UpstreamModel`、Responses Lite 和 Agent Identity 行为，客户端仍看到原始请求模型。
- 管理端用量新增 Request ID 过滤并沿用大表快速分页；requested/upstream model 统计口径与最终转发模型对齐。支付看板改为按币种分组展示，继续保持 fork 的人民币默认、汇率、手续费、升级抵扣和实际成本口径。
- Caddy 配置关闭会造成 SSE 缓冲的压缩链路，并加入可移植的配置回归脚本；CI 只在 Ubuntu 验证该脚本，未恢复 Apple Container 或改变 `linux/amd64 + GHCR` 发布约束。
- 可用渠道移动端、分组描述与下拉框边界、监控时间线、注册推广码、安全审计配置、Gemini/Grok/Composite 路由和依赖安全更新均已同步；官方 sponsor 清理随 release 保持一致。
- 10 个上游拆分文件的增量已移植回 fork 聚合模块后继续删除；签到、运营中心、人民币成本、账号归档、Web 创作台、生图管理、备份恢复和 fork 更新来源均保留。
- 发版前全面审核修复：Live 映射保存失败会在独立超时内补偿关闭已创建的上游会话，observer 拨号重试期间持续续租并在租约丢失时终结；设置局部 PUT 先合并存量值再做跨字段校验；邮箱别名候选达到安全上限时失败关闭，避免固定截断产生漏判。

### v0.1.166 合并验证

- `merge-tree` 预检和实际合并共确认 26 个冲突路径，其中 10 个为上游拆分文件的 modify/delete 冲突；解决后无未合并路径、无冲突标记，10 个拆分文件保持删除。
- 后端 `TZ=UTC go test -tags=unit -count=1 ./...` 与 `TZ=UTC go vet -tags=unit ./...` 通过；额外覆盖设置局部更新、面板限流、用量 Request ID、OpenAI reasoning failover、WebSocket 逐轮模型和支付多币种测试。
- `make test-integration` 已执行；除 `internal/middleware` 和 `internal/server/routes` 的 Redis testcontainers 用例外，其余包通过。上述两包因本机 Docker daemon 未运行、无法连接 Docker socket 而未执行到断言，需由具备 Docker 的 CI 复验。
- 前端 `pnpm test:run` 通过 209 个测试文件、1449 个测试；`pnpm typecheck`、`pnpm lint:check` 和 `pnpm build` 均通过。多币种收入图的共享坐标轴保持中性数值，tooltip 按数据集实际币种格式化。
- `/bin/sh deploy/test-caddyfile-cache.sh` 通过；签到、运营中心、生图任务、成本聚合、备份恢复关键文件及 `DoodleXu/sub2api` 镜像/更新来源检查通过。
- `backend/cmd/server/VERSION` 保持 `0.1.231`，本次只合并 `refs/tags/upstream/v0.1.166^{}`，没有合入标签之后的 `upstream/main` 提交。

本次 `v0.1.165` 合并说明：

- 新增 ChatGPT Live 网关与 `/v1/live`、Codex realtime calls 路由，接入组级开关、并发租约、用量记录及 macOS attestation；API Key 鉴权快照升至 v18，同时保留 fork 的人民币定价、reasoning effort、限额后继续调度和聚合分组字段。
- Claude Opus 5 的模型清单、Bedrock 默认映射、定价、上下文窗口和限流 scope 已迁入；OpenAI/Grok/Gemini 同步吸收 Responses item ID 净化、input namespace 清理、池模式同账号重试、Grok 孤立 tool choice/5xx 冷却及 Gemini 图片输出修复。
- `usage_logs.session_id` 贯通普通网关、OpenAI、图片、Grok 和批量图片入口，用于关联客户端显式会话标识；fork 聚合仓储同时补齐既有 `image_input_tokens` / `image_input_cost` 的单条、批量、best-effort 写入与读取，继续保留独立 `image_first_output_ms` 口径。
- Ollama Cloud 用量改为按请求活动驱动刷新，并修复 PostgreSQL 14/15/16 到期判断；公告编辑新增预览与统一富文本样式，弹窗继续保留 fork 的 body overflow 恢复和 DOMPurify 清洗。
- 注册查重增加邮箱别名规范化、根点与并发竞态防护；前端 Live 能力探测在旧测试桩或缺失方法时显式降级为不支持，避免未处理 Promise。
- 冲突解决继续使用 fork 聚合模块承载上游拆分文件语义，没有恢复已删除的 10 个拆分文件；签到、运营中心、人民币成本、账号归档、Web 创作台、生图管理、备份恢复及 `linux/amd64 + GHCR` 发布约束均保留。

## 2026-07-24 Fork 定制：OpenAI 限额后继续尝试调度

- OpenAI 账号编辑页新增账号级“达到限额后仍尝试调度”开关，持久化于 `extra.openai_continue_scheduling_after_limit`；该字段必须保留在调度快照白名单中，后续同步上游账号编辑器、调度查询或快照投影时不得丢失。开关开启且账号未被其他健康门禁阻断时，管理端统一显示“超频中”，不再显示“限流中”、恢复倒计时或 429 徽标，并将账号归入可调度的活跃状态筛选。
- 开启后仅绕过限额类阻断：5h/7d 自动暂停、API Key 总量/日/周本地额度、账号级 `rate_limit_reset_at`、模型级限流和 429 内存冷却；账号自定义的 429 临时不可调度规则也不能覆盖本开关。手动暂停、归档、过期、401/403、过载、非 429 临时不可调度、代理隔离及请求级错误继续按原规则阻断，避免把凭据或传输故障误当作配额限制。
- 开启该开关的账号组成独立“超频优先层”：每个请求第一次选号时只读取一次候选账号池，并划分为超频与普通两层；存在可用超频账号时先按原调度策略选择一个账号，该优先级高于 `previous_response_id`、会话粘性、静态优先级和普通账号评分。若所选超频账号失败，本次请求后续选号排除整个超频层并直接回退到普通健康账号，避免在超频账号之间连续消耗故障转移次数；Grok 等非 OpenAI 平台不执行超频预选。
- 超频账号的上游账号级/服务级错误强制尝试普通账号，并标记为不可直接透传；普通账号随后成功时用户无感，普通账号仍失败时按普通账号的最终错误响应。若没有普通账号可用，用户侧只收到通用网关失败，不暴露超频账号的原始上游响应。请求体过大等请求级错误不强制换号，已向客户端写出语义响应后的流式错误也不执行不安全重放。`/v1/messages/count_tokens` 作为无状态预检不创建粘性绑定；普通账号保持原有错误契约。

本次 `v0.1.164` 合并说明：

- 新增 `composite` 聚合分组及模型路由表，可把公开模型名按 endpoint、优先级和匹配规则路由到 Anthropic、Gemini、OpenAI、Antigravity 或 Grok 子分组；模型列表、账号复制、订阅计划、渠道监控和网关调度均识别聚合分组。公开别名未配置显式渠道价格时按实际转发模型计费，避免别名误命中家族价格或静默零价；fork 的日/周/月订阅、人民币金额和账号成本统计继续保留。
- Ollama 账号新增 Cloud 官方用量读取、加密会话保存、手动刷新和可选后台刷新；会话、自动刷新开关及快照均视为服务受管字段，普通账号编辑、批量更新、复制和 CRS 同步不能注入或误覆盖。保存浏览器 Cookie 的请求体整体不写入审计日志，避免会话明文长期留存。
- OpenAI OAuth 透传会把字符串或单对象 `input` 规范化为列表；流式响应异常断开会按代理维度短暂隔离，收到成功终态后清除状态。fork 的 Responses Lite 工具载体、生图桥接门控、首图 TTFT、逐轮图片计费快照、Agent Identity 脱敏和原生 Codex 空 manifest 行为继续保留。
- 支付新增支付宝面对面预下单与移动端应用深链，并继续保留 fork 的人民币默认币种、订阅美元兑人民币换算、手续费、升级抵扣和历史空币种回填；管理端订阅计划允许选择 `composite` 订阅分组。
- 同步 Grok 402 冷却、简易模式默认图片能力、渠道价格模型名归一化、CC Switch Grok Build 归类、具体 GPT-5.6 测试模型和限流恢复日期展示等修复；账号归档过滤、自动倍率探测、每美元人民币成本调度及 Ops 生图 Avg 口径保持不变。
- 8 个上游拆分文件的增量已移植回 fork 聚合模块，没有恢复已删除的拆分文件；签到、运营中心、人民币成本、账号归档、Web 创作台、生图管理和批量生图关键入口继续保留。部署镜像与在线更新仓库仍指向 `DoodleXu/sub2api`，发布继续限定 `linux/amd64` + GHCR。

本次 `v0.1.163` 合并说明：

- 分组新增 OpenAI 推理强度上限和精确映射，字段、Ent schema、迁移、管理 API、复制分组、API Key 鉴权快照、HTTP 与 WebSocket 请求改写及前端编辑器均已接入；fork 原 v16 快照已包含订阅、峰值、视频和网页搜索计费字段，因此合并后统一提升为 v17，避免两个独立 v16 schema 被误判兼容。
- Grok 吸收 `/responses/compact` 调度与转换、Codex 客户端工具往返、OAuth 模型同步和模型级策略 403 隔离；OpenCode、CodeBuddy 与 Grok 原生会话 header 纳入稳定粘性路由，同时继续保留 fork 对 Responses Lite 工具载体、生图桥接、Agent Identity 请求级脱敏和显式缓存工具语义的约束。
- OpenAI/Codex 的 hosted `image_generation` 工具图片 token 合并进 Responses 计费；Anthropic 强制缓存计费的非流式响应会同步把 input token 归类为 cache read。调度器保留配额元数据、隔离 `LastUsedAt` 缓存写、输出无可用账号排除原因；渠道监控解密失败后停止继续调度。
- 优雅关停即使超过等待预算也会执行 Cleanup，避免缓冲用量和计费记录丢失；Redis 支持 ACL username，代理探测支持双栈回退，SSE 紧凑格式、call_id 长度限制、系统日志清理错误提示和倍率有效小数展示已同步。
- 管理端账号工具菜单、分组表单、Ops 面板及全站移动端布局吸收上游窄屏修复；账号工具菜单仍保留 fork 自动倍率探测设置，分组表单仍保留日/周/月订阅类型，支付页继续保持人民币默认、升级抵扣和多费率手续费行为。部署镜像继续使用 `ghcr.io/doodlexu/sub2api`，前端 Axios 保持 fork 已审计的 `1.18.1`。
- 5 个上游拆分文件的增量已移植回 fork 聚合模块，没有恢复已删除的拆分文件；签到、运营中心、人民币成本、账号归档、Web 创作台、生图管理和 Ops 生图 Avg 关键入口继续保留。

本次 `v0.1.162` 合并说明：

- 入口安全吸收可信代理、转发客户端 IP 自定义 header、API Key IP 列表局部更新、请求头读取超时与大小限制；fork 继续保持 `trusted_proxies: []` 和“不默认信任转发 IP”的安全默认值，不执行上游把历史 false 自动翻为 true 的兼容迁移。
- 管理端图片存储支持运行时读取和更新 S3 配置；动态 uploader 已接入 fork 异步图片任务的原子终态、待确认对象清单、失败补偿、周期清理和重启恢复，单次任务始终使用同一 uploader 快照，避免热切换时跨存储清理。
- OpenAI/Codex 吸收 Responses 生图能力筛选、模型发现、首轮 failover、缓存计费与 SSE 热路径优化；Grok 吸收客户端工具缓存、免费额度配置、视频代理与配额刷新，并继续保留 fork Responses Lite、Agent Identity 脱敏、首图 TTFT 和每轮图片计费快照。
- 运营邮件报告补齐结构化摘要变量和中英文模板；订阅剩余天数、有效期复数、计划币种及管理员计划列表展示已更新，同时保留 fork 按订阅类型显示日/周/月额度的规则。
- 更新检查支持 GitHub Token，在线更新/回滚请求超时与服务端限制对齐；S3 secret 继续拒绝进入备份导出，pnpm 11 的 `form-data@<4.0.6` 安全覆盖已迁到实际生效的 workspace 配置。
- 账号工具菜单补齐自动倍率探测的中英文标题、间隔、成功和失败文案；标签容器允许收缩换行，开关、输入框和保存按钮固定不收缩，修复原始 i18n key 撑宽菜单并把控件挤出可视区域的问题。
- 上游 API Key 计费倍率探测新增 New API 兼容回退：原生 `/v1/sub2api/billing` 返回 404/405 时，以同一 API Key 只读查询 `/api/log/token`，从最新有效消费日志提取实际 `group_ratio`；样本时间决定新鲜度，旧日志不会因轮询续期，无日志明确显示“暂无计费样本”，前端将该值标记为消费日志观测值而非上游实时声明。
- OpenAI 自动低倍率调度对明确不支持倍率探测的 API Key 账号，改用账号“每刀成本”（累计人民币成本 / 累计标准计费）参与排序和高级成本权重计算，并按可热更新的“调度美元兑人民币基准汇率”（默认 `7.2`）换算为与上游倍率一致的无量纲成本；汇率变化会触发调度快照重建。未探测、过期或无有效成本样本的账号仍保持未知，不改变既有兜底顺序。仅在成本策略生效时为调度快照批量加载成本统计，策略热切换会异步请求快照重建；统计失败时复用缓存中的标准计费分母并结合账号最新人民币成本重新计算，继续调度且不发布错误零值，避免请求热路径扫描用量日志或因统计查询异常阻断账号选择。
- 合并后全面审核补强动态图片存储与订阅币种兼容：后台生命周期天数可由环境变量和管理端完整读写；图片与备份 S3 设置读取异常不再回落并覆盖已存密钥，备份 S3/记录/定时配置读取失败不再被吞没或覆盖历史数据，备份 S3 更新会通知复用它的图片 uploader 失效，瞬时读取或建连失败按有界间隔自动重试；任务创建时固定 uploader，热关闭或切换存储后仍在原存储完成上传与补偿，关闭期间的清理登记受控且超时任务会释放 uploader 快照。历史空币种统一迁移为 `CNY` 并同步数据库默认值，管理端恢复币种编辑并默认人民币；同时将 `golang.org/x/text` 升级至 `v0.39.0`，消除 `GO-2026-5970` 非法输入死循环风险；部署文档同步保持“不默认信任转发 IP”的 fork 安全口径。
- Grok 保留 fork 的显式工具语义：Free OAuth 的纯客户端函数工具缓存默认关闭，只有账号开关、请求头或严格 Claude Desktop 指纹才允许加入缓存路由工具；API Key 原生 Chat Completions 不再携带 OAuth CLI 身份头，Chat→Responses 在 `instructions` 已声明 JSON 时不重复插入 developer 消息。
- Ops Monitoring 的“生图 Avg”固定使用绿色展示，不复用普通 TTFT 红黄阈值；生图本身是长耗时任务，该数值继续用于观察真实首图平均等待时间，不作为常规首 Token 延迟告警状态。
- 4 个上游拆分文件的增量已移植回 fork 聚合模块，没有恢复已删除的拆分文件；签到、运营中心、人民币成本、账号归档、Web 创作台和生图管理入口均保留。

本次 `v0.1.159` + `v0.1.160` + `v0.1.161` 合并说明：

- 安全面迁入 API Key 凭证长度限制、鉴权查询并发保护、负缓存失效 outbox、无效鉴权滥用限流和入口拒绝聚合；session binding 与敏感操作 step-up 按官方 v0.1.161 改为默认关闭，避免升级后隐式改变既有会话和管理流程。
- 新增官方 Prompt Audit 后端协调器、迁移、管理 API、路由与前端工作台，并接入 Responses、Chat Completions、Messages、WebSocket、Alpha Search 和媒体提交入口；继续保留 fork 风控中心、内容审核与 cyber 会话屏蔽链路。
- OpenAI Responses/WS 吸收流式 content part/full output、模型级临时冷却和完整生命周期控制；fork 每 turn 图片计费快照、首图耗时、图片计数、Agent Identity 请求级脱敏和 Responses Lite 行为继续保留。
- Grok 合入受保护媒体访问、图片/视频 endpoint 规范化、媒体资格探测、Free 账号缓存判定与加密内容恢复；纯 function tools 不再隐式注入搜索工具，避免改变模型工具选择。
- 管理订阅支持过期记录原地续期并重置周期用量；运营设置改为启动预热、请求热路径只读内存快照，管理更新立即刷新快照。
- 前端运行时同时加载 fork 单体语言包与上游模块化语言包，模块化键覆盖旧键；补齐中英文键对称测试，修复账号上游声明倍率标题、未探测状态和 Prompt Audit 文案显示原始 key 的问题。
- 部署吸收 BuildKit 原生架构构建、Go/pnpm 缓存和 Redis 持久化参数换行修复，同时保留 `ghcr.io/doodlexu/sub2api`、`UPDATE_REPOSITORY=DoodleXu/sub2api` 与 fork 镜像来源标签。
- 合并后审核修复 Prompt Audit Worker 长时间复用旧配置的问题：每次领取任务前重新读取活动配置，并在原子 claim 时记录实际执行版本；关闭审计、缩减 worker 或切换节点后不再继续用旧快照清空积压队列。异步图片任务恢复扫描覆盖尚未产生对象清单的 `processing` 记录，进程重启后会按执行超时转失败；提交入口增加单实例与单 API Key 有界准入，默认上限分别为 128 和 8，超限返回 429。
- 发版门禁修复上游合并遗留的内容审核与 Grok media 未使用兼容 wrapper，并将 Axios 从 `1.16.0` 升级到 `1.18.1`，消除 `GHSA-gcfj-64vw-6mp9` 高危代理继承漏洞；不通过新增或延期安全例外绕过扫描。
- 冲突解决继续使用 fork 聚合模块承载上游拆分文件语义，没有恢复已删除的 10 个拆分文件；签到、运营中心、人民币成本、账号归档、Web 创作台和生图管理入口均保留。

本次 `v0.1.157` + `v0.1.158` 合并说明：

- 安全与管理面迁入上游 session binding、管理员 step-up 2FA、操作审计日志与保留周期设置；前端保留 fork 运营中心入口，并新增独立 `/admin/audit-logs` 路由和侧栏项，避免与 `/admin/ops`、`/admin/operations` 混用。
- 账号、分组和渠道监控模板复制能力已接入；账号列表同时保留 fork 的归档/取消归档和批量归档操作，并加入上游 API Key 计费倍率探测、自动探测设置、单账号/批量探测和可信度提示。
- OpenAI Responses 吸收 Agent Identity、invalid task 单次恢复、显式拒绝字段逐项重试、API Key 5xx/413 failover、错误响应脱敏、首输出等待、拼接 JSON 修复和 `response.failed` 调度语义；fork 的 Responses Lite `additional_tools`、字符串 arguments、JSON mode、生图归档与首图 TTFT 字段继续保留。
- WS v2 合并畸形事件拒绝、终态尾随文档连接隔离、握手/终态模型级瞬时冷却和 idle close；同时继续保留 fork 每 turn 图片计费快照、`image_first_output_ms`、归档输入和 direct relay 生命周期绑定。
- Grok OAuth 自定义 base URL 现按上游 v0.1.158 行为生效，图片/视频媒体请求仍按 endpoint 类型切换官方 API；健康状态对账要求测试夹具和真实账号同时具备 active/schedulable、refresh token 与未过期 token，避免陈旧账号状态静默复用。
- 图片计费新增 `image_input_tokens` / `image_input_cost`，后端 usage 提取、计费和前端明细展示已接入；fork 的人民币成本、实际成本、图片归档和 Ops 生图 Avg 口径保持不变。
- 上游异步图片任务、S3 存储、订阅币种、审计日志和分组复制迁移与服务均已接入；迁移 runner 按完整文件名记录，因此 fork 已存在的同数字前缀迁移不需要重编号。
- 冲突解决继续使用 fork 聚合模块承载上游拆分文件语义，没有恢复已被 fork 删除的聚合拆分文件；`VERSION` 保持 `0.1.223`，部署仍维持 `linux/amd64` + GHCR 约束。

历史 `v0.1.155` 合并说明：

- 上游 Admin UI 请求级 Server-Timing 已合入，默认关闭；启用后通过响应头展示 total/app/db/redis/dependency 耗时。fork 的 Ops 动态直方图与生图 TTFT 聚合继续保留，两者分别观察“单次后台请求内部耗时”和“历史网关请求延迟”，不共享持久化口径。
- OpenAI 长上下文计费改为账号级布尔开关且默认关闭，字段、迁移、API、CRS 同步、影子账号继承和 usage log 审计标记已移植进 fork 聚合文件；人民币成本小时聚合与实际成本口径保持不变。
- Codex models manifest 采用上游 API Key 自定义上游、短期缓存与账号故障转移，同时保留 fork 的 `TryCodexModels` 回退，避免无可用 manifest 账号时破坏客户端内置模型列表。
- 原生 Responses namespace 的请求展平与响应还原覆盖 HTTP、passthrough 和 WSv2；fork 继续保留 Responses Lite `additional_tools`、function arguments 字符串、JSON 大整数、JSON mode 与 hosted 生图隔离行为。
- Grok Responses 官方转发现已接入 fork 聚合入口，并吸收 `reasoning.content=null` 清洗、滚动 24 小时免费额度、Web SSO 批量导入、OAuth 新账号探活与监控中心 Grok 支持；文生视频继续按上游规则把无输入图片的 `grok-imagine-video-1.5` 改写为 `grok-imagine-video`，图生视频则保留 1.5 模型。
- 生图链路加入非流式 JSON keepalive、流式最终状态修正与客户端 Lite 图片工具保留；fork 的生图并发槽、异步归档队列、Web 创作台恢复态和管理端资产安全访问继续保留。
- 调度器全量重建合并、账号/代理到期事件处理、系统日志 host 筛选、HTTP/2 keepalive PING、reset credits 检测和 `/v1/messages` 精确映射修复已合入。
- 冲突解决未恢复 `usage_log_repo_insert.go`、`admin_account.go`、`openai_gateway_forward.go`、`openai_gateway_usage.go` 等上游拆分文件；相关行为均移植到 fork 现有聚合模块，减少结构漂移带来的隐性回归。
- 部署继续遵循 fork 的 `linux/amd64` + GHCR 生产约束，未恢复 Apple Container、DockerHub 或多架构发布路线；`VERSION` 继续保持 fork 的 `0.1.222`。
- merge-tree 与合并后检查确认签到、运营中心、人民币成本、账号归档、Web 创作台和生图管理核心文件仍存在；账号 OAuth 更新继续拒绝归档账号，调度与批量操作仍过滤 `archived_at`。
- 2026-07-14 fork 调整官方 Ops Monitoring 的请求时长分布：移除固定 `0-100ms` 至 `2000ms+` 桶，改为按当前所选时间窗口及平台/分组筛选结果的实际最小、最大请求时长动态生成最多 6 个对数桶；窄范围继续使用等宽桶，并为原始日志查询设置 5 秒上限，兼顾长尾辨识度和大窗口资源保护。后续同步上游若改动 `ops_repo_histograms.go` 或 `OpsLatencyChart.vue`，需保留动态量程行为。
- 2026-07-14 Ops Monitoring 的 TTFT 卡新增“生图 Avg”：原 `first_token_ms` 继续保留全部流式请求的首 token 口径，另以 `usage_logs.image_first_output_ms` 记录流式首次 partial/final 图片或非流式完整图片响应的真实可用输出时间，并统一 API Key、OAuth、Responses、HTTP passthrough 与 WS v2 direct passthrough 入口，同时排除视频请求；WS direct relay 按成功写入的 `response.create` 为每个 turn 分配序号并登记起点，收到 `response_id` 后再绑定，因此首 token、首图和 duration 均包含 `response.created` 前的上游排队时间；适配层按同一序号保存 request/upstream/image billing model、size、service tier 与 reasoning effort 快照，终态不会串用其他轮次或退化为聊天模型/default size。每个 direct passthrough `response.create` 还会保留客户端 `event_id`，缺失时注入内部唯一值；若上游以可恢复 `error.error.event_id` 拒绝该轮但不生成 `response_id`，relay 会精确撤销对应 timing 与计费快照，避免下一轮错绑。首图与最终图片数按 turn 跟踪，重复出现于 `output_item.done`/`response.completed` 的同一图片不会重复计数。小时/日预聚合保存独立样本数和加权平均值。历史行无法从 lifecycle 事件到达时间还原真实首图时间，因此保持 NULL；已提交的 `175_ops_image_generation_ttft_average.sql` 保持 checksum 不变，新增 `177_add_usage_log_image_first_output_ms.sql` 负责清理早期草稿基于 `first_token_ms` 生成的不可信聚合值，后续仅统计新产生的可信样本。
- 2026-08-03 Ops Monitoring 首行的“平均账号切换趋势”和“吞吐趋势”不再固定为 `360px`，三块面板统一保留 `360px` 最小高度，并在桌面四列网格中按“并发 / 排队”面板的实际高度拉伸；并发维度或数据项变化导致左侧增高时，右侧图表会同步填满同一行高度。

历史 `v0.1.153` 合并说明：

- Codex Responses→Chat 的 `input[].type=additional_tools` 已改由上游官方 `EffectiveResponsesTools` 统一读取，移除 fork 重复的 `ExpandResponsesLiteTools` 路径；fork 继续保留 Responses Lite 生图桥接门控、`responses_required`、custom/namespace/tool_search 回程还原和字符串形式 `web_search_call.action` 兼容。
- Grok 正式迁入 xAI API Key、OAuth prompt cache、第三方 base URL、Chat→Responses 缓存桥、限流持久化、视频编辑/延长与模型同步。`grok` 默认别名重新交由 xAI 官方映射解析为 `grok-4.5`，显式账号映射仍优先，避免 fork 旧的 `grok-4.3` 强制别名阻断新缓存桥。
- Codex `/alpha/search` 网页搜索按次计费已迁入 fork 聚合结构：分组支持 `web_search_price_per_call`，API Key auth snapshot 升至 v16，计费使用不含高峰因子的基础倍率；未恢复 `admin_group.go`、`openai_gateway_usage.go` 等已删除拆分文件。
- OpenAI WebSocket 入站会话加入按 API Key 的有界 lifecycle lease；同时吸收真实 upstream endpoint 记录、平台感知的无账号诊断、用量日期本地化和 API Key 最近使用 IP 查询索引优化。
- 部署继续遵循本 fork 的 `linux/amd64` + GHCR 生产约束。上游 Apple Container 固定依赖 `linux/arm64` 且默认使用上游镜像，因此本次未保留其脚本、文档、CI 与环境变量入口；保留手动部署 `.env` 的 `chmod 600` 加固。
- merge-tree 与合并后检查确认签到、运营中心、人民币成本、账号归档、Web 创作台和生图管理核心文件仍存在；账号调度继续过滤 `archived_at`，人民币成本小时聚合和今日实际成本字段仍保留。

历史 `v0.1.151` 合并说明：

- 上游行为修复已移植：Codex identity header pairing、Codex image generation tool strip、OpenAI Fast/Flex 用户级规则、setup-token 后台刷新、Grok `reasoning_effort` 兼容、usage request_type legacy alias 过滤。
- 冲突解决策略：不恢复 fork 已删除的上游拆分文件，保留当前 fork 文件结构，在现有模块内移植对应行为和测试。
- fork 额外修复：为 OpenAI `json_object` JSON mode 增加统一的受管请求兼容兜底，覆盖原生 API Key HTTP、Chat -> Responses、OAuth 和 WebSocket 入站；当 input 缺少 `JSON/json` 关键字时自动补最小 developer 指令，同时保留 function call `arguments` 的字符串类型和 JSON 大整数精度。raw passthrough 不做该变换。
- 生图桥接保持历史兼容：Codex hosted 生图桥接开启后，非 Responses Lite 的 HTTP 与 WebSocket 受管请求继续自动注入 `image_generation` 工具，并将顶层 `image_gen` namespace 归一为单一 hosted 工具，避免改变既有生图能力。
- 2026-07-12 选择性回迁上游 main 的 Codex 工具桥接修复：Responses→Chat fallback 支持 `custom`/`namespace`/`tool_search` 工具转换与回程还原。fork 继续对纯 `image_generation`、`web_search` 等 Responses-only hosted 工具保留 `responses_required` 保护，但混合 Codex 本地工具时允许 fallback 丢弃 hosted 工具并保留终端/SSH/MCP 工具能力。
- 2026-07-12 fork 继续补齐上游尚未覆盖的 Codex Responses Lite：`gpt-5.6-sol` 等模型将工具放在 `input[].type=additional_tools` 而非顶层 `tools`；Chat fallback 现会提取并合并这些工具、移除已消费的载体，并使用同一有效工具集合完成 custom/tool_search/namespace 回程还原与 Responses-native 资格判断，避免 macOS Codex 经 Chat 上游时丢失 `exec`/终端/MCP 工具。
- 2026-07-12 fork 对 Responses Lite 单独隔离 Codex 生图桥接：当 `input[]` 含 `type=additional_tools` 时，其中的 `image_gen` 只视为能力声明，不触发图片权限、计费或并发槽，也不自动混入顶层 `image_generation`、`tool_choice=auto` 或生图提示；仅在当前轮显式选择生图工具或最新有效输入为 `image_generation_call` 时允许桥接。非 Lite 请求继续保留历史自动桥接行为。该规则避免原生 Responses 上游忽略 Lite 载体中的 `exec`/SSH/MCP 工具：同一 `gpt-5.6-sol` 请求走账号 399 的 Chat fallback 时工具正常，走账号 1011 的原生 Responses 且命中无条件生图注入时退化为纯文本；1011 上带 Codex UA 的 8 次复现均提示无 `exec`，绕过生图桥接后同账号 4 次均返回 `custom_tool_call`。后续同步上游或调整生图能力时必须保留 Responses Lite 的协议形状门控、非 Lite 兼容行为，以及 HTTP/WebSocket 原生透传回归。

## 核心 fork 定制功能

### 1. 签到

定位：用户侧每日签到奖励、运营侧签到配置和预算控制。

主要差异：

- 新增签到奖励计算、连续签到倍率、暴击、每日/月度预算、用户月限额和预算耗尽兜底奖励。
- 支持按照实际成本或余额消费口径判断签到资格。
- 用户侧有常驻签到入口，余额明细中将签到奖励识别为独立来源。
- 运营中心可查看签到趋势、记录，并导出签到数据。

关键代码：

- `backend/internal/service/daily_checkin_service.go`
- `backend/internal/handler/daily_checkin_handler.go`
- `backend/internal/service/setting_service.go`
- `frontend/src/components/common/DailyCheckinButton.vue`
- `frontend/src/components/user/profile/ProfileCheckinCalendarCard.vue`
- `frontend/src/views/admin/OperationsCenterView.vue`
- `frontend/src/views/user/RedeemView.vue`

关键迁移：

- `backend/migrations/145_user_checkins.sql`
- `backend/migrations/149_daily_checkin_controls.sql`
- `backend/migrations/155_daily_checkin_operations.sql`
- `backend/migrations/157_daily_checkin_budget_fallback.sql`

相关提交线索：

- `3aeca6bdd 签到：接入每日奖励前端入口`
- `df65f1003 支持签到运营控制与预算统计`
- `af787aad4 feat: 增加签到运营中心`
- `598e52b9b feat: 支持签到预算保底奖励`
- `80b9376e2 fix: 修复签到率超过百分百`

同步上游注意：

- 上游如果改动设置结构、公开 settings API、余额变更记录、用户 profile 或兑换记录，要检查签到字段是否仍被完整序列化。
- 上游如果新增自己的签到/奖励体系，应优先避免并存两套奖励履约路径，统一到一个余额入账和审计模型。

### 2. 运营中心

定位：在官方 admin/ops 运维监控之外，fork 增加面向运营行为的数据看板和导出能力。

主要差异：

- 新增 `/admin/operations` 页面和后端 routes，承载运营概览、签到趋势、签到记录、数据导出等。
- 与 dashboard 聚合、签到设置、用量统计、导出进度等模块联动。
- 运营接口统一接受 IANA 时区与闭区间日期，响应携带 `as_of`、覆盖范围、数据质量和来源；长周期查询优先复用用户日聚合并仅从原始日志补齐实时尾部。
- Dashboard 日期边界按请求时区的日历日计算，禁止用固定 24 小时推导 DST 日期；非服务端日界线的用户趋势改读小时聚合，并在 SQL 中按请求 IANA 时区归日。
- 概览明确区分“区间最后一天 DAU”和“区间请求用户”，提供上一周期对比；页面按 Tab 懒加载，查询失败会保留分区错误状态并提示旧数据风险。
- 签到资格规则以 append-only 快照保存，历史达标率按当时门槛和消费范围计算；在线明细默认脱敏邮箱，完整导出继续要求 step-up。
- 签到日/月预算与 `user_checkins.checkin_date` 始终使用服务端签到时区；浏览器时区只用于独立的观察性运营区间，不能改变签到资格或预算口径。规则历史同时覆盖专用签到更新与管理后台系统设置写入入口，无关设置更新不读取或追加历史。
- 经营分析聚合用户增长、D1/D7/D30 API 留存、在线支付收入、管理员手动充值、实际扣费、上游账号成本、签到奖励成本、模型与分组贡献；在线支付按 ISO 币种拆分，贡献利润以 USD 实际扣费减去 USD 账号账面成本和奖励计算，CNY 真实上游成本仅独立展示。
- 经营分析的模型统计和用户消费排行显式返回 `data_available`、`aggregation_complete` 与 coverage；未覆盖时禁止把空聚合显示成 `0` 或计算贡献毛利。超过 31 天时只降级隐藏分组明细，其他长周期指标继续加载。
- 日预算与月预算预测分开：日预算展示今日剩余比例和预计可发放人次，只有月预算才展示预计耗尽天数。
- 导航中需要和官方 `/admin/ops` 区分：`ops` 更偏系统运维，`operations` 更偏业务运营。

关键代码：

- `backend/internal/server/routes/admin.go`
- `backend/internal/handler/admin/setting_handler.go`
- `backend/internal/handler/admin/setting_handler_operations_export_test.go`
- `backend/internal/repository/dashboard_aggregation_repo.go`
- `frontend/src/api/admin/operations.ts`
- `frontend/src/views/admin/OperationsCenterView.vue`
- `frontend/src/views/admin/operations/OperationsBusinessInsights.vue`
- `frontend/src/views/admin/operations/DailyCheckinTrendChart.vue`
- `frontend/src/views/admin/operations/OperationsOverviewTrendChart.vue`
- `frontend/src/router/index.ts`

相关提交线索：

- `af787aad4 feat: 增加签到运营中心`
- `ee04cd744 feat: 增强运营中心分析与导出`
- `6f1b04407 fix: 修复运营中心记录筛选分页`
- `912ab8a68 fix: 修复运营中心签到配置保存问题`
- `bc92bd30a fix: 优化运营中心与生图导航展示`

同步上游注意：

- 上游若调整 admin route、菜单权限、settings handler 或 dashboard repository，需确认 `/admin/operations` 入口仍可见且权限正确。
- 避免把运营中心和官方 Ops Monitoring 的接口、i18n key、菜单 key 混用。

### 3. 成本核算

#### 2026-10-26：独立上游成本与账面毛利（本地实现，尚未部署）

- 新增独立成本采集，不再以倍率接口成功作为读取 `/v1/usage` 的前提；兼容 Sub2API 实际扣费和 New API 明确额度换算，倍率同步仍独立。
- 从首次成功采集建立基线，按同来源、同区间核对收入和成本；账号页与仪表盘复用同一财务汇总，未知/过期/部分覆盖明确展示，不以本地估算填充已核对利润。
- 追加来源、绑定、采集快照、区间及修订记录；最小收入财务投影独立于原始日志保留期。同 Key 去重，换 Key 和异步任务保留创建时来源，归档/删除不抹去历史成本。
- API 为增量扩展，旧客户端扣费、配额和调度利润门保持原逻辑；人民币现金利润和模型/用户级实际成本分摊不在本次范围。
- 迁移 250/251、接口、状态、验证和影子发布步骤见 `docs/UPSTREAM_COST_ACCOUNTING_CN.md`。本次新增金额不能与旧版累计估算拼接为一套已核对历史账。


定位：在官方 token 计费基础上，fork 增加人民币实际成本、账号成本和每美元成本统计，用于经营分析。

> 历史说明：本节中 2026-09-24 之前关于 API Key 每刀成本、成本账本、成本快照和调度成本信号的条目仅用于追溯旧版本行为，已由本次收敛迁移删除。当前实现只保留 OAuth `total_cost_cny` 手工输入；API Key 账号按当前窗口的用户实际扣费与账号实际成本计算利润及利润率。

- 对已通过 `/v1/sub2api/billing` 确认为 Sub2API 系列的 API Key 上游，成本探测额外请求其 `/v1/usage`，账号列表的今日成本直接使用 `usage.today.actual_cost`，不再对该值乘倍率或套用本地模型定价；New API `/api/log/token` fallback 只用于倍率识别，不把 `group_ratio` 当作实际成本。

主要差异：

- 账号上增加 `total_cost_cny`，支持创建、更新、批量更新和增量成本录入。
- usage/dashboard 聚合返回 `total_account_cost`、`total_cost_cny`、`average_cost_cny_per_usd`、`today_real_cost_cny` 等字段。
- dashboard 成本链路为“账号累计成本账本 + 今日账号日聚合 → 单行成本快照”，请求时只读取成本快照，禁止对 coverage 前缀/尾部同步回扫 `usage_logs`；`/admin/dashboard/cost-summary` 与核心 Token 快照独立，成本聚合故障只返回最近 30 分钟内旧值并标记 `stale`，不会拖垮首屏。
- 管理员保存单个或批量账号的 `total_cost_cny`（含 API Key 增量成本）后，立即废弃 Redis 成本摘要，并在 2 秒 debounce 窗口内合并重算单行成本快照；无需重扫 `usage_logs`，首页“今日人民币实际成本”不会继续显示保存前的账号成本。
- 新增 `usage_account_cost_totals` 单表账本：每个账号独立保存账号倍率成本、标准成本和 `last_processed_usage_id` 检查点。后台只处理标记为待核算的账号及检查点后的 usage；首次按账号低速分批回填（包含已有软删除账号），请求路径始终只读账本，不再保留 `usage_logs GROUP BY account_id` 兜底。写入触发器同时防护序列 ID 与事务提交顺序不一致的边界：检查点之前的晚提交 usage 会触发该账号精确重建，不会静默漏账。
- 已追平账本上的单行 usage 删除、成本字段修正和跨账号移动直接按 OLD/NEW 值增量修正账本；未处理尾部只标记 pending，只有部分账本等不确定状态才回退整账号重建，避免常规历史修正重扫账号全部 usage。
- Dashboard 首次/迁移回填使用 watermark 上的持久化 cursor、target 和 running 状态按日推进；实时调度遇到进行中的历史回填会跳过重复尾部扫描，重启或下一轮 worker 可从断点继续。
- Dashboard 成本快照保留归档/软删除账号的历史累计成本口径；当前活动账号过滤继续由运维与调度类指标单独负责，避免账号归档导致历史成本从 Dashboard 消失。
- `197_usage_account_cost_lookup_index_notx.sql` 对普通 `usage_logs` 保持并发建索引；迁移执行器检测到分区父表时改为创建父级分区索引、对子分区逐个并发建索引并 attach，支持中断重试和幂等，不会对分区父表直接执行 PostgreSQL 不支持的 `CREATE INDEX CONCURRENTLY`。
- 历史账号成本与默认无筛选模型统计共用独立覆盖水位，启动后先处理当前小时和最近日期，再向历史倒序按日分块；每个分块独立获取并释放聚合锁，实时聚合优先。完整历史区间 coverage 不足时成本显示“聚合中”、用户趋势/排行/模型统计返回局部不可用，均不回扫大表；包含当前未结束日期的请求会把未来尾部截到实际小时聚合水位，完整历史日仍使用日表，当前日期使用小时表，避免默认首屏因次日零点尚未覆盖而错误返回空数据。
- 手动范围重算在重建账号、用户和模型聚合后同步推进三类覆盖水位，避免模型表已重建但模型 coverage 仍停留在旧位置。
- `snapshot-v2` 对趋势、模型、分组、用户趋势和排行实行 3 秒独立预算，允许部分成功并返回 `partial_errors` / `section_durations_ms`；核心统计使用 1 秒预算。Redis 统计缓存默认调整为 2 分钟新鲜、30 分钟兜底。
- 管理后台 dashboard 展示人民币总成本、今日实际人民币成本、平台维度每美元人民币成本。
- 运营中心经营指标严格保留币种边界：在线支付收入按支付 ISO 币种分别展示，后台手工充值、实际扣费、账号账面成本与奖励按 USD 口径展示，真实上游成本按 CNY 展示；贡献利润仅使用同为 USD 的实际扣费、账号账面成本与奖励计算，禁止把多币种支付额或人民币真实成本直接相加。
- 管理后台用量总览、模型分布、分组分布及展开的用户明细中，橙色“实际成本”统一按账号逐条核算：`账号累计人民币成本 / 已发布累计标准计费 × 筛选范围内标准计费`，金额单位为 `¥`。未录入人民币成本或尚无有效标准计费分母的账号贡献为 `0`，禁止套用全局平均每刀成本；默认模型统计即使复用 Token 聚合表，也会按当前账号每刀成本重新计算该列。
- 账号及 dashboard 的“每刀成本”分母统一使用标准成本账本（等价于 `SUM(usage_logs.total_cost)`），不受 `account_rate_multiplier` 或 `account_stats_cost` 影响；账号实际累计成本和今日实际成本仍保留倍率口径。账号级 dashboard 聚合额外维护标准计费列，避免快照请求回扫 `usage_logs`。
- 2026-08-11 成本展示与调度降频：账号累计成本账本额外保存最近一次完整发布值；普通增量或精确重算完成前，管理端与成本调度继续使用该发布值，只有首次尚无完整结果时显示为空。Dashboard 成本快照也改读发布值；普通增量 pending 不阻塞快照，精确重建则必须等工作账本完整追平后才能重新发布 complete。账本增量与历史账号成本 coverage 回填拆成独立预算，由独立的集群单实例 leader 每 10 分钟固定触发一次维护：账本每轮最多 128 个账号批次但受 2 分钟预算约束，且不占用实时 Dashboard 聚合锁；历史回填保留 128 块预算，只在写入单个范围时短暂竞争共享聚合锁。常规 Dashboard 聚合不再刷新成本快照，避免跟随高频聚合周期或副本数持续追算。
- 归档账号不删除累计账本；归档且无新增 usage 的账号不会再次扫描，晚到 usage 由数据库触发器重新标记待核算。成本聚合和 Dashboard retention 对原始 `usage_logs` 严格只读，不会因为核算、回填或成本快照刷新而清理历史明细。管理员显式清理、单条删除或成本字段修正由触发器优先按差额更新账本，并把受影响小时写入 `usage_account_cost_dirty_buckets` 异步重算；只有无法安全计算差额的部分账本状态才回退精确重建。后台普通账号删除沿用 `SoftDeleteMixin`，保留该账号的 usage 与累计账本，确保历史成本不丢失；只有绕过软删除的显式物理删除才由外键级联清理 usage 与账本。
- 显式 usage 清理采用半开时间范围 `[start, end)`；删除完成后先让数据库成本快照变为未完成并清除 Redis 成本缓存，再异步重算受影响范围并刷新快照，重算期间不会继续展示旧的“已完成”口径。成本核算路径没有删除 `usage_logs` 的行为。
- 调度器主动同步账号快照时，优先使用账本中的标准成本分母重算当前 `total_cost_cny / total_standard_account_cost`；账本回填未完成或数据库读取失败时才保留旧缓存，避免管理员修改累计成本后继续使用过期的每美元成本比例；恢复旧缓存时也不会把含账号倍率的实际成本误当作标准成本分母。
- 首次生产切换必须先执行迁移，并让不承接账号列表/Dashboard 流量的固定版本实例完成低速回填；确认 `pending_accounts=0`、抽样账本一致且成本快照已刷新后再切换读流量，避免回填期间展示部分累计值。
- 支付、订阅、订单金额显示统一为人民币口径，订阅升级抵扣和手续费/限额也有 fork 修正。用户充值支付方式严格跟随服务商管理顺序，第一个可用服务商为默认支付方式；除保持原有 Stripe 成对手续费配置外，其他服务商可独立设置手续费率，留空继承全局费率、显式填写 `0` 表示免手续费。

关键代码：

- `backend/ent/schema/account.go`
- `backend/internal/service/admin_service.go`
- `backend/internal/repository/account_repo.go`
- `backend/internal/repository/usage_log_repo.go`
- `backend/internal/repository/dashboard_aggregation_repo.go`
- `backend/internal/handler/admin/dashboard_snapshot_v2_handler.go`
- `backend/internal/service/dashboard_service.go`
- `frontend/src/api/admin/dashboard.ts`
- `frontend/src/views/admin/DashboardView.vue`
- `frontend/src/types/index.ts`
- `frontend/src/components/account/AccountUsageCell.vue`
- `frontend/src/components/account/AccountTodayStatsCell.vue`

关键迁移：

- `backend/migrations/140_add_account_total_cost_cny.sql`
- `backend/migrations/141_dashboard_account_cost_aggregation_tables.sql`
- `backend/migrations/142_remove_dashboard_cost_trend.sql`
- `backend/migrations/196_usage_account_cost_totals.sql`
- `backend/migrations/197_usage_account_cost_lookup_index_notx.sql`
- `backend/migrations/224_account_cost_last_published_totals.sql`
- `backend/migrations/226_dashboard_account_model_standard_cost.sql`
- `backend/migrations/150_restore_dashboard_account_cost_columns.sql`
- `backend/migrations/152_usage_dashboard_user_stats.sql`
- `backend/migrations/174_dashboard_account_cost_hourly.sql`
- `backend/migrations/193_dashboard_cost_snapshot.sql`

相关提交线索：

- `d5d3dc3cc 功能：新增账号人民币成本统计`
- `17d1362aa 修复：完善仪表盘每美元成本统计`
- `309071396 fix: 统一仪表盘与账号每刀成本口径`
- `02a8f8097 feat: 增加今日人民币实际成本展示`
- `87df54f17 feat: 完善支付手续费与限额口径`
- `cbfd3c5d5 fix: 收口订阅下单金额口径`

同步上游注意：

- 上游若重构 usage log、dashboard aggregation 或 account schema，必须保留 `total_cost_cny`、账号小时/日成本聚合、模型小时/日聚合、单行成本快照，以及“coverage 不完整时绝不在 dashboard 请求中回扫原始日志”的边界。
- 上游若重构 usage retention、账号归档或成本修正流程，必须保留每账号累计账本、ID 检查点事务性、归档账号无新增即不重扫，以及“成本聚合绝不删除原始日志、显式数据变更只触发对应账号重算、普通账号软删除保留 usage 与账本、物理删除才级联清理”的边界。
- 成本口径涉及经营数据，合并后至少跑 dashboard/usage/account 相关测试，并人工检查后台金额单位是否仍为 `¥`。

### 4. 账号归档

定位：账号生命周期扩展。归档账号保留历史数据，但默认隐藏并停止调度/后台批量操作。

主要差异：

- 账号 schema 新增 `archived_at`，归档独立于原始 `status`，避免覆盖真实上游状态。
- 默认账号列表、调度候选、OAuth 刷新、计费倍率探测、分组容量和后台批量操作会过滤归档账号；Spark 影子同时继承母账号的归档生命周期。
- 支持单账号归档/取消归档和批量归档，前端显示独立归档状态。
- 运维统计排除归档账号，避免历史账号污染当前容量和健康度。
- 归档只冻结生命周期和调度行为，不删除 `usage_account_cost_totals`；取消归档无需历史回填，历史成本继续计入 Dashboard 和账号成本展示。

关键代码：

- `backend/ent/schema/account.go`
- `backend/internal/repository/account_repo.go`
- `backend/internal/service/admin_service.go`
- `frontend/src/views/admin/AccountsView.vue`
- `frontend/src/components/account/AccountStatusIndicator.vue`
- `frontend/src/components/admin/account/AccountActionMenu.vue`
- `frontend/src/components/admin/account/AccountBulkActionsBar.vue`

关键迁移：

- `backend/migrations/148_add_account_archived_at.sql`

相关提交线索：

- `639a3e2f1 后端支持账号归档生命周期`
- `cccffd6c7 后端跳过归档账号后台操作`
- `836838853 前端支持账号归档管理`
- `d5530a071 修复归档导出与后台契约覆盖`
- `fbab8dbb7 fix: 排除归档账号的运维统计`

同步上游注意：

- 上游若改账号调度、账号列表筛选、批量编辑、导入导出、账号状态展示，需要逐处确认 `archived_at IS NULL` 过滤没有丢失。
- 不要把归档实现成普通 `status=archived`，否则会破坏原始状态和恢复后的调度判断。

### 5. Web 创作台

定位：用户侧浏览器内的生图创作入口。

主要差异：

- 新增 Web Console 开关和默认端点设置：`web_console_enabled`、`web_console_default_endpoint`。
- 用户侧前端 `/console` 仅支持通过 OpenAI-compatible `/v1` 异步 Images 接口生图和本地会话存储；对话模式已移除。
- 内置“主端点”使用站内相对 `/v1` 路径，不再把对外展示的 `api_base_url` 当作浏览器跨域请求地址；自定义端点仍保留绝对 URL 和目标端 CORS 约束。历史会话中保存的旧主端点会在恢复轮询时自动映射回站内路径。
- 生图模式只使用上游异步 Images 契约：浏览器以用户选中的 API Key 请求 `/v1/images/generations/async` 或 `/v1/images/edits/async`，再用同一 Key 轮询 `/v1/images/tasks/{task_id}`。
- 2026-08-02 起，创作台轮询保留 HTTP 状态与上游错误码，只对网络故障、5xx、408/425/429 等可恢复错误继续重试；任务 404、鉴权失败等确定性 4xx 会立即停止、标记本地消息失败并清除失效任务引用。离开 `/console` 时通过 `AbortController` 取消全部在途任务查询和等待定时器，避免旧组件在后台继续轮询、重新进入后叠加重复请求。
- 图片引用、蒙版和生成结果写入浏览器 Cache Storage；对象存储 CORS 阻止读取图片字节时，生成结果降级为预签名直链展示，但缓存、下载和复用为编辑参考图仍需桶允许前端来源的 `GET`/`HEAD`；删除会话只清理本地会话及其浏览器图片缓存，不再创建或删除 fork 自建后端任务/归档记录。
- 2026-11-29 起，创作台模型与参数改由 `imageModels.ts` 能力目录统一维护：提供 `gpt-image-2.6-sunburst`、`gpt-image-2.6-flare`、`gpt-image-2.5-sunburst`、`gpt-image-2.5-flare`、`gpt-image-2`、`gpt-image-1.5`，移除已于 2026-10-23 下线的 `gpt-image-1`；默认模型仍为 `gpt-image-2`，不因升级静默切换用户成本。模型列表用所选 Key 调 `/v1/models` 收敛（已应用分组白名单，日期快照按族识别），拿不到或无已知图片模型时回退完整目录。质量档位按模型提供（2.5/2.6 额外 `xhigh`/`max`，各模型均有 `auto`）；2.6 额外提供 `complexity`（low/medium/high，省略时模型默认 high），其他模型不发送；透明背景仅对 1.5/2/2.5 提供并强制 PNG/WebP；1.5 只给标准尺寸。比例在未选尺寸时按模型换算：自定义尺寸模型换算为精确比例且最长边不超过 2048（保持原 2K 计费档），1.5 仍映射到最接近的标准尺寸；选择显式尺寸时比例禁用。切换模型会清掉新模型不支持的取值。网关对这些字段只透传、不校验，前端收敛是唯一防线。
- 同期修复创作台缺陷：提交阶段失败（额度不足、网络错误等）的助手消息标记为失败并可重新生成，加载时把遗留的“无任务 ID 却处于进行中”消息转为失败态；删除或超出 50 个上限被淘汰的会话在组件生命周期内记为已丢弃，在途轮询醒来不再把会话写回列表，并同步释放 blob URL 与 Cache Storage；处理中轮询只在状态变化时落盘；重新生成绑定消息所属会话并清理旧结果缓存；输入法组合输入时回车不提交；压缩率允许 0；参考图限制 PNG/JPEG/WebP 且最多 8 张（含“用作参考图”入口）；蒙版必须是带透明通道的 PNG，且与 PNG 首图尺寸不一致时阻止提交；下载以实际 MIME 决定扩展名、延迟 revoke，跨域直链在新标签打开而不是把当前页导航走；预览改为 `object-contain` 不裁切非方图；轮询达到上限后提示刷新继续；`localStorage` 写满时给出提示而不中断流程；端点、Key、模型选择记入本地偏好。
- 自定义端点 API Key 外发提示：创作台用 Bearer 头把用户完整 API Key 发给所选端点，因此不限制为同源（保留备用线路能力），改为双向明示。管理后台“创作台”设置卡片在启用时常驻警告，并列出“自定义端点”与默认端点中会进入创作台端点列表（OpenAI 兼容、绝对地址）且与当前页面及对外 API 地址均不同源的主机；用户侧选中站外端点时，在端点下方提示 Key 会发往的主机。同源判断统一使用 `utils.ts` 的 `webConsoleExternalEndpointHost`。
- 2026-11-29 起，创作台接入 GPT Image 2.5/2.6 原生输出能力，能力标记同样维护在 `imageModels.ts`（`gifOutput`/`svgOutput`/`markup`）。按官方文档，GIF 动图与 SVG 矢量只对 2.6 Sunburst/Flare 开放（文档未对 2.5 声明，不提供），markup 标注层对 2.5/2.6 开放。GIF：生成与编辑均可，提供帧数（`frame_count` 2–16，默认 9）与每帧时长（`frame_duration_ms` 20–2000ms，按 10ms 取整，默认 200），这两个字段只随 GIF 发送；不发送 `output_compression`，不能与蒙版同用。SVG：仅生成模式可选，张数锁定为 1（请求层也强制 `n=1`），不发送 `output_compression`；切到编辑模式自动回落 PNG。markup：编辑时单独上传透明 PNG，以 multipart `markup` 字段提交，作用于第一张参考图；上传时校验带透明通道，提交时校验与 PNG 首图尺寸一致，与蒙版在上传和提交两处互斥；标注层同参考图/蒙版一样写入 Cache Storage 并在本地会话只保存缓存键，刷新后重新生成时缓存丢失会报错而不是静默降级为无标注编辑。格式选项按模型、背景（透明背景排除 JPEG/GIF/SVG）与任务模式收敛，切换模型或模式时不可用的格式回落 PNG。互斥规则集中在 `webConsoleImageRequestConflict`，界面提交前和 `asyncImageTasks.create` 发请求前各校验一次。GIF/SVG 依赖上游账号权限，选项与选中后的提示都标注“可能不可用”；上游也可能按 PNG 返回，下载扩展名以实际 MIME 为准。后端可透传的 `svg` 作者选项对象（作者模型与推理强度）官方文档未说明，创作台暂不提供。
- 2026-11-29 起，异步 Images 提交入口 `AsyncImageHandler.Submit` 支持复合分组（composite）Key：先按合成路由决策（显式路由优先，缺省回退内置模型识别）解析出具体平台，只接受解析到 openai/grok 的请求；校验、内容审计、任务元数据 `platform` 与后台执行都使用解析后的平台，与同步 Images 路由一致。模型无法解析或解析到不支持 Images 的平台时返回 400，非复合分组的平台门禁（非 openai/grok 返回 404）不变。轮询按任务归属读取，不受平台影响。创作台在 OpenAI-compatible 端点下同时列出 openai 与 composite 分组的 Key（`compatiblePlatformsForEndpoint`），跨页恢复任务时也接受原 composite Key 继续轮询；无可用 Key 时提示“仅支持 OpenAI / 复合 分组的 API Key”。

关键代码：

- `frontend/src/views/user/WebConsoleView.vue`
- `frontend/src/features/web-console/imageModels.ts`
- `frontend/src/features/web-console/pngInfo.ts`
- `frontend/src/features/web-console/utils.ts`
- `frontend/src/features/web-console/storage.ts`
- `frontend/src/api/asyncImageTasks.ts`
- `backend/internal/handler/image_task_handler.go`
- `backend/internal/server/routes/user.go`
- `frontend/src/router/index.ts`
- `frontend/src/utils/featureFlags.ts`

关键迁移：

- `backend/migrations/159_image_generation_archive.sql`
- `backend/migrations/160_web_console_image_task_user_delete.sql`

相关提交线索：

- `cab313bb1 feat: 增加网页工作台系统设置`
- `70c6469b3 feat: 接入网页工作台 OpenAI 对话`
- `e2aa0554a feat: 优化网页工作台 Responses 工具调用`
- `6a3144067 feat: 支持 Web Console 生图编辑任务`
- `5e51eada3 fix: 优化网页工作台图片生成体验`
- `619f725f5 fix: 收口网页工作台生图任务状态`
- `bb19e5fd8 fix: 恢复创作台编辑生图缓存素材`

同步上游注意：

- 上游若更新异步 Images 路由或任务结果格式，要同步检查 `utils.ts`、`asyncImageTasks.ts` 与创作台轮询逻辑的请求/响应兼容。
- 上游若改异步任务错误契约或轮询实现，必须保留“确定性 4xx 终止、临时错误有限重试、组件卸载主动取消”三条边界，不能恢复无差别重试或跨路由存活的后台轮询。
- 上游若调整公共设置加载或路由守卫，要确认 Web Console 开关仍在刷新后生效。
- 上游若新增/下线图片模型或改变 `quality`、`complexity`、`background`、尺寸约束，要同步更新 `imageModels.ts` 能力目录及其测试；后端 `openai_images_direct.go` 的直调模型白名单与 `pkg/openai/constants.go` 模型目录也要与前端目录一致。
- 上游若调整 GIF/SVG/markup 的模型范围或约束（帧数/时长区间、SVG 的 `n`、markup 与 mask 互斥、编辑端点能否出 SVG），要同步更新 `imageModels.ts` 的能力标记、`webConsoleImageRequestConflict` 与帧参数区间，并核对后端 `openai_images.go` 的解析与校验是否一致。
- 上游若改写 `image_task_handler.go` 的平台门禁，必须保留复合分组按解析后平台提交的逻辑（`resolveAsyncImageCompositePlatform`），并以 `TestAsyncImageHandlerSubmitResolvesCompositePlatform` 回归。

### 6. 生图管理

定位：admin 侧只读浏览上游异步生图任务已经写入对象存储的结果。

主要差异：

- 2026-07-22 起统一采用上游 `/v1/images/generations/async`、`/v1/images/edits/async` 与 `/v1/images/tasks/{task_id}`：Web 创作台直接使用用户选中的同一 API Key 提交和轮询，不再维护 fork 自建的 `web_console_image_tasks` 执行器。
- 移除本地/S3 双轨归档运行时、独立归档设置、归档清空与签名资产代理；历史 `image_generation_records`、`image_generation_assets`、`web_console_image_tasks` 表和迁移暂时保留为遗留数据，不再读写，也不在升级时自动删除历史文件。
- 2026-07-31 起，标准 OpenAI/Grok 非流式生图与编辑复用异步生图桶做尽力归档，但不改写客户端原始响应；流式响应不归档，归档通过有界后台队列执行，不占用标准请求并发槽，队列满或归档失败都不阻断标准请求。
- 2026-07-31 起，管理后台“生图管理”拆分为“生图队列”和“生图结果”：队列复用 Redis 异步任务记录和现有执行器，只读展示状态、耗时、失败原因和结果链接，支持状态筛选、游标分页和可见页面两秒轮询；结果页继续按配置前缀列举异步图片桶对象，提供分页、容量、更新时间、预签名预览和下载。接口强制限制在异步图片前缀内，复用备份桶时不能浏览 `backups/`。
- 2026-08-11 起，生图结果页的对象统计改为返回当前异步图片前缀下的完整图片总数；对象列表按 S3 `LastModified`（写入桶时间）倒序排列，使用“写入时间 + 对象键”游标分页，确保最新图片在首页、最老图片在最后一页。完整前缀清单按前缀使用短 TTL 缓存并通过 singleflight 合并并发加载，翻页复用同一份已排序清单；上传、删除或不确定上传会使匹配前缀缓存失效，避免每页重复全量扫描和排序。
- 2026-08-02 起，生图队列在执行态 Redis TTL 键之外写入 PostgreSQL `image_task_history` 历史表，后台可查看已完成/失败/处理中全部历史记录，并通过 `start_date`/`end_date` 与浏览器时区按日期筛选；历史结果仍只投影安全运营元数据，不暴露 prompt 或内部对象键。创建和终态转换使用 PostgreSQL 事务包住待提交历史状态，再执行 Redis 写入/CAS；Redis 写入失败时事务回滚，数据库提交结果不明确时使用独立短超时清理或按 Redis 现态对账。若 Redis key 在转换窗口内过期，历史记录落为 `failed/task_expired`，不恢复为永久 `processing`。
- 生图队列复用管理后台统一的表格、筛选、开关和弹窗组件：页面标题只由全局顶栏展示，任务内容使用不透明表面和可换行的停止原因；自动轮询仅原位更新数据，首次加载后不再反复切换骨架屏。
- 管理页除异步上传/删除/生命周期读取权限外，还要求对象存储凭证具有 `ListBucket`/`ListObjectsV2` 权限；页面本身只读，对象保留与删除继续由异步任务补偿和桶生命周期规则负责。
- 创作台把提交时的 API Key ID、端点和 `imgtask_*` 保存到本地会话，用原 Key 恢复轮询；结果 URL 会写入浏览器 Cache Storage，避免预签名 URL 到期影响已打开会话；若桶 CORS 拒绝脚本读取，则保留当前预签名直链用于 `<img>` 展示且不把签名持久化到本地会话。

关键代码：

- `backend/internal/service/image_storage_browser.go`
- `backend/internal/repository/image_storage_s3.go`
- `backend/internal/handler/admin/image_generation_handler.go`
- `backend/internal/server/routes/admin.go`
- `frontend/src/views/admin/ImageGenerationsView.vue`
- `frontend/src/api/admin/imageGenerations.ts`
- `frontend/src/api/asyncImageTasks.ts`
- `frontend/src/views/user/WebConsoleView.vue`

关键迁移：

- `backend/migrations/159_image_generation_archive.sql`
- `backend/migrations/160_web_console_image_task_user_delete.sql`

历史归档实现提交线索（仅用于识别遗留表和旧数据，不应恢复为运行时双轨）：

- `702056526 feat: 增加生图归档与异步任务`
- `2fb77e392 fix: 补齐生图归档禁用开关`
- `4bed2d614 fix: 补齐生图归档存储统计`
- `5820ec76d fix: 改进生图归档管理体验`
- `7af485fd1 perf: 优化生图归档图片加载`
- `245ac7045 fix: 收口生图归档清空并发边界`
- `756bcde07 fix: 明确清空生图终态归档`
- `a72fefe17 fix: 收口归档图片资产安全返回`

同步上游注意：

- 上游异步图片任务、对象存储结果格式或路由变化时，Web 创作台和生图管理必须同步跟随同一契约，禁止重新引入第二套任务表、执行器或本地归档。
- 排障优先查 `image_task:*` Redis 任务、异步图片桶对象和 `image_task.offload_*` 日志；历史 `web_console_image_tasks` 与归档资产记录不再代表当前运行状态。

## 其他 fork 差异

### 公开首页支持模型展示

- 默认公开首页的“已支持的 AI 模型”区域明确展示 Grok，并复用现有支持状态、深浅色主题和响应式换行样式；后续同步上游首页时需保留该入口。

关键代码：

- `frontend/src/views/HomeView.vue`
- `frontend/src/i18n/locales/zh.ts`
- `frontend/src/i18n/locales/en.ts`

### Microsoft Clarity 全站分析

- 系统设置新增受控的 `clarity_enabled` 与 `clarity_project_id`，只接受布尔开关和格式受限的 Project ID，不提供任意自定义 JavaScript 输入，避免后台设置成为持久化脚本执行入口。
- 生产环境由嵌入式前端服务在 `index.html` 的 `<head>` 中生成固定 Clarity bootstrap，并复用逐请求 CSP nonce、公开设置注入、HTML 缓存失效和 ETag 机制；开发环境的 Vite HTML transform 保持等价行为。
- Clarity 启用时才动态向 `script-src`、已有的 `script-src-elem`、`connect-src` 和 `img-src` 加入 `https://*.clarity.ms`；禁用或 Project ID 无效时脚本与 CSP 来源均失败关闭。
- 该集成覆盖公开页、用户控制台和管理后台全部 SPA 路由，不包含 Cookie Consent、ConsentV2、路由排除或 DOM 遮罩逻辑。同步上游设置、CSP 或嵌入式前端改动时必须保留字段校验、nonce 注入、动态 CSP 和缓存刷新四条边界。

### 订阅与支付增强

差异包括订阅升级抵扣、退款预览、支付手续费与限额、订阅绑定 API Key、周配额批量重置、高峰倍率、支付金额展示口径修正，以及管理端订单列表独立展示用户 ID。

- 订阅升级抵扣保留原有“按已支付金额与剩余天数折算”的计算方式，但允许原订阅分组与目标套餐分组属于同一平台时跨组抵扣（例如 OpenAI 标准组与轻量组）；跨平台仍拒绝。候选订阅、订单回溯、创建订单和支付履约校验保持同一平台口径。

关键代码：

- `backend/internal/service/payment_subscription_upgrade.go`
- `backend/internal/service/payment_fulfillment.go`
- `backend/internal/service/subscription_service.go`
- `backend/internal/handler/admin/subscription_handler.go`
- `frontend/src/views/admin/orders/AdminPaymentPlansView.vue`
- `frontend/src/components/payment/OrderTable.vue`
- `frontend/src/components/payment/SubscriptionPlanCard.vue`
- `docs/PAYMENT_CN.md`

相关提交线索：

- `68ce438bc feat(payment): support subscription upgrade credits and refund previews`
- `d9baa5011 feat(payment): show subscription upgrade credits in admin orders`
- `44fef5b28 订阅：完善支付履约、密钥绑定与签到后端`
- `0b4e6d73f feat: 支持批量重置订阅周配额`
- `f75aa0ed9 fix: 支持所有订阅类型高峰倍率`

`v0.1.150` 同步说明：

- 已采用上游支付履约 lease 和 stale worker 保护，同时保留 fork 的独立订阅记录、升级抵扣、`fulfilled_subscription_id` 和订单备注恢复逻辑。
- `SUBSCRIPTION_ASSIGNED`、`SUBSCRIPTION_SUCCESS`、已记录订阅 ID 和精确订单备注均可作为恢复锚点；恢复时仍执行幂等返佣，避免重复发放权益或漏返佣。
- 独立订阅创建、升级来源撤销、订单关联和履约审计已收敛到同一事务，并以 lease version 条件更新订单；旧 worker 失去 lease 时会整体回滚，升级目标创建失败也不会提前撤销原订阅。
- 升级订单通过 `upgrade_claim_active` 和部分唯一索引独占来源订阅；取消、过期及未支付的渠道创建失败会释放占用，历史未占用的已支付订单会在获取履约 lease 时原子补领，避免同一剩余价值被并发重复抵扣。
- 来源订阅软删除现在必须实际影响一行；对于旧版本已撤销来源并写入 `SUBSCRIPTION_UPGRADE_CREDIT_APPLIED`、但尚未创建目标订阅的半完成订单，重试会校验审计中的来源 ID 并继续原子发放。没有匹配审计的已删除来源仍拒绝自动恢复，避免误用其他订单或管理员撤销的权益。
- 订阅配额重置已接入上游原子 `ResetUsageWindows` 与窗口起点 CAS 参数；fork 的周配额批量重置继续保留，批量重置按单订阅原子提交所选窗口。

### OpenAI 路由与调度增强

差异包括严格优先级调度、试验性调度、路由解释、上游余额展示、Responses 原生工具账号能力区分、Codex 官方额度重置、工具调用参数归一化。

关键代码：

- `backend/internal/service/openai_gateway_service.go`
- `backend/internal/handler/openai_gateway_handler.go`
- `backend/internal/pkg/openai/`
- `frontend/src/components/account/OpenAIQuotaResetCell.vue`

相关提交线索：

- `d55113a74 feat: 增加 OpenAI 严格优先级调度策略`
- `eca091c08 feat: 新增 OpenAI 试验性调度`
- `53543364d feat: 增加 OpenAI 路由解释和上游余额`
- `2767be90b fix: 区分 Responses 原生工具账号能力`
- `582399afb feat: 增加 Codex 官方额度重置`
- `a8b927ab3 fix: 兼容 Codex 工具调用参数类型`

`v0.1.150` 同步说明：

- 已迁入 compact SSE 原始 output item 保留、缺失 compaction item 补全、SSE 心跳提交后的协议错误回传，以及 API Key compact 强制 JSON `Accept`。
- 已迁入 GPT-5.6 `max` reasoning effort、候选模型后缀推导、Codex compact `max -> xhigh` 降级和 Codex `0.144.1` User-Agent 一致性。
- OpenAI 缓存读写 token 现按多种上游字段解析，普通输入、cache read、cache write 三类计费桶保持互斥，避免 cache write 重复计费。
- Anthropic 转 Responses/Chat Completions 时会同时保留总输入、cache read 和 cache creation 明细；非流式及流式终止事件不再把缓存创建 token 隐藏为普通输入，避免下游成本核算口径漂移。

`v0.1.151` 合入后的 fork 链路加固：

- 渠道缓存首次加载失败时显式 fail-closed；刷新失败时仅短暂沿用最近一次成功快照，不再把数据库故障伪装成“无渠道限制”。
- OpenAI 请求在账号选定后，按渠道映射、账号映射和 compact 映射得到的最终模型预检价格；图片模型交由媒体计费链路。上游完成后若仍缺价，会持久化 `pricing_pending` 原始用量供对账，不再生成零费用已结算账单。所有计费任务在 worker 队列拒绝或停止时同步兜底，`drop/sample` 配置不再影响账务完整性。
- Responses 显式图片请求继续在路由前抢占图片并发槽；Codex bridge 自动注入的图片工具则按最终账号归一化 payload 抢槽。WebSocket 每个 turn 使用同一最终 payload 语义，并在 turn 结束或上游早期 failover 时释放槽位。
- Responses 流读取超时、单行超限和异常 EOF 不再由 service 注入非终态 `type:error`；由 handler 统一发出一个规范的 `response.failed` 终态。
- Responses→Chat 缓冲转换兼容上游将 `web_search_call.action` 返回为字符串，避免整条终态事件因非关键字段反序列化失败而被丢弃。
- Codex models manifest 只从组内选择可解析出 backend access token 的 OpenAI OAuth/影子账号；纯 API Key 组返回合法空 manifest，让客户端保留随版本发布的内置模型 catalog，避免 `/v1/models?client_version=...` 持续返回 502/503，也避免不完整元数据覆盖 Codex 内置指令。
- Chat Completions 与 Responses 恢复 `model_not_found` / 临时容量不足分类；compact 与 Responses 原生能力不足仍保留专用错误语义。
- 图片归档把启用检查、记录创建、解码和存储统一纳入有界后台任务，并设置总超时；超时后使用独立 cleanup context 持久化失败终态，避免请求完成后无界保活 base64 数据或记录永久停在 pending/running。
- 上游异步图片任务入口使用 `image_storage.max_inflight_tasks` 和 `image_storage.max_inflight_tasks_per_api_key` 做进程内有界准入；恢复扫描不能只依赖 `pending_object_keys`，必须同时覆盖上传前崩溃的 `processing` 任务。
- 非流式响应体与 SSE 单行默认上限统一为 `128MB`，部署样例和中文文档使用同一口径，兼顾 4K base64 图片与内存保护。

### 通知、风控与内容审计增强

差异包括渠道监控全局通知、Bark 通知模板、通知免打扰、风控 hash 白名单、内容审计用户处置、邮件群发和退订。

- 充值满赠邮件模板保留独立的微信群二维码图片地址输入；替换时同步正文图片与原图链接，支持 HTTP/HTTPS 地址校验，并随 HTML 保存为自定义模板，重新套用后仍可编辑。选择模板时使用该模板保存的二维码，不被当前正文的旧地址覆盖；地址无效时阻止发送预检与确认发送，并清除旧预览和废弃在途预览响应。此输入仅修改当前邮件正文，预览使用更新后的内容，不影响收件范围和发送速率。

- 邮件群发已从 settings JSON 任务状态升级为专用任务/收件人表：逐收件人原子状态、稳定 Message-ID、数据库租约恢复、SMTP 上下文取消、有限重试、未知投递隔离、90 天保留清理、发送前预检、服务端分页脱敏收件人明细均为 fork 定制能力；收件人 claim/终态写入失败时任务必须释放租约并保持可恢复，失去租约的 worker 禁止继续标记完成，最终完成写入不得覆盖并发到达的取消请求。同步上游时必须保留迁移 `225_notification_email_broadcast_jobs.sql`、群发仓储和管理页 API/UI。
- SMTP 已接受邮件但投递记录写入失败，以及 SMTP DATA 写入/结束阶段结果不明时，收件人标为 `uncertain`，禁止自动重发；错误分类使用类型和 SMTP 响应码，发送过程中新增的退订正确计入跳过。每次 SMTP 尝试（含重试）通过数据库持久化发送时隙遵守群发 RPM，重启后继续生效；等待时隙期间不提前领取收件人。收件人采用分页读取和 COPY 批量写入，常规完成计数增量更新。同步上游时保留迁移 `248_email_broadcast_send_slots.sql`。
- 邮件群发的用户范围可选 `min_balance_exclusive` 门槛，按创建任务时 `users.balance > 门槛` 筛选；预检与正式创建共用收件人解析，续发使用已固定的收件人快照。自定义用户/邮箱范围不支持余额门槛，草稿和管理页保留该筛选配置。
- 邮件群发管理页提供候选收件人数实时预览；候选预览只做管理员鉴权，不要求敏感操作 step-up，正式发送及发送前预检仍要求二次验证。群发 RPM 支持 `0.01` 至 `30` 的小数速率，发送任务表通过迁移 `247_email_broadcast_fractional_rpm.sql` 保存低于 1 的 RPM。
- 邮件群发新增内容模板库：内置充值满赠提醒（30/50/100/200/300/500 对应 2%/3%/6%/8%/9%/10%），支持自定义模板的服务端保存、套用、更新与删除。模板仅保存标题、HTML 正文、语言和按钮，不保存收件范围、余额过滤或 RPM；自定义模板使用 settings 独立键存储，无新增迁移。写入和删除要求 step-up；列表与邮件内容预览只需管理员鉴权。内容预览复用实际群发邮件外框与渲染服务，以示例收件人展示主题、正文、按钮和退订页脚，前端在经过净化的 sandbox iframe 中提供桌面/手机预览。修改邮件后旧预览失效，避免展示过期内容；不得将预览接口接入实际 SMTP 投递。

关键代码：

- `backend/internal/service/notification_service.go`
- `backend/internal/service/notification_email_service.go`
- `backend/internal/service/content_moderation.go`
- `backend/internal/repository/content_moderation_hash_cache.go`
- `frontend/src/views/admin/RiskControlView.vue`
- `frontend/src/views/admin/EmailBroadcastsView.vue`
- `frontend/src/views/public/EmailUnsubscribeView.vue`

相关提交线索：

- `3cfd0a354 feat: 增加渠道监控全局通知设置`
- `d14c668ef feat: 增加通知免打扰时段配置`
- `4d6eda7fb feat: 支持 Bark 通知模板`
- `7f03cef37 feat: 支持风控输入 Hash 加白`
- `a8e4d6133 feat: 持久化风控 Hash 白名单`
- `0c53c55ee feat: 增加内容审计用户处置策略`
- `e001ba6c9 feat: 完善邮件群发和退订管理`

### 批量生图 MVP

当前仓库还有批量生图相关文档和实现，和 Web 创作台/生图管理的归档链路有关，但它是另一条批处理任务线，不应和 Web Console 生图任务混淆。

关键文档和代码：

- `docs/BATCH_IMAGE_MVP.md`
- `frontend/src/views/user/BatchImageGuideView.vue`
- `backend/internal/service/batch_image_public.go`
- `backend/internal/service/batch_image_billing_recovery.go`
- `backend/migrations/159_batch_image_foundation.sql` 及后续 `batch_image` 迁移

### 发布与 bcol.cc 部署

当前 fork 的发布链路按实际生产目标 `root@bcol.cc` 收敛，只发布 `linux/amd64`：

- GitHub Release 保留 `sub2api_<version>_linux_amd64.tar.gz` 与 `checksums.txt`，用于在线更新和 GHCR 拉取失败时的手动兜底。
- Docker 镜像只推送 GHCR 单架构标签：`ghcr.io/doodlexu/sub2api:<version>`、`:<version>-amd64`、`:latest`。
- 不再发布 Windows / Darwin / Linux arm64 二进制，不再构建 arm64 镜像、DockerHub 镜像或 multi-arch manifest。
- `CI` 和 `Security Scan` 只在分支 push / PR / schedule 跑，tag push 只触发 `Release`，避免同一发版 SHA 重复跑检查。
- 发版 tag 必须指向已推送到默认分支且 `CI` / `Security Scan` 已通过的 commit；不要对未经过分支检查的临时 SHA 直接打 tag。

同步上游注意：

- 上游如恢复多架构 GoReleaser、DockerHub 或 QEMU 配置，除非生产目标变化，否则不要重新引入。
- bcol.cc 是 Docker Compose 部署，更新时优先使用 `ghcr.io/doodlexu/sub2api:<version>`，必要时可用 linux/amd64 release asset 在服务器上重建本地镜像。

## 待关注上游 main 变更

当前 fork 已包含官方 release `v0.2.19`。后续同步时仍应重新读取 GitHub Releases 元数据，并重点复核聚合分组计费、入口鉴权安全、Prompt Audit、Agent Identity、Grok OAuth/media 路由、Responses/WS 协议、异步图片任务与账号归档过滤，不能沿用旧 release 的提交清单推断最新状态。

## v0.1.229 发布验证

- 上游同步：完整合入官方 release `v0.1.164`，处理 20 个冲突路径（含 8 个 modify/delete），继续由 fork 聚合模块承载上游拆分语义。
- 后端门禁：`go test ./...` 全量通过，重点覆盖 composite 路由与计费、Ollama Cloud 会话与用量、OpenAI OAuth 输入规范化、流式断连代理隔离和审计日志凭证省略。
- 前端门禁：使用 pnpm `9.15.9` frozen install；Vitest 全量 `205` 个测试文件、`1418` 项用例通过，`vue-tsc --noEmit`、ESLint 和生产构建通过。
- 发布版本：`backend/cmd/server/VERSION` 更新为 `0.1.229`；GitHub Release 与 GHCR 继续只发布 `linux/amd64`。

## v0.1.228 发布验证

- 上游同步：完整合入官方 release `v0.1.163`，保留 fork 聚合模块结构及签到、运营中心、成本核算、账号归档、Web 创作台和生图管理等定制行为。
- 审核修复：默认 `deploy/docker-compose.yml` 补齐 `REDIS_USERNAME` 环境变量透传，与 `.env.example`、dev/local/standalone Compose 模板及后端 Redis ACL 配置保持一致；使用非空 ACL 用户名渲染 Compose 后确认变量进入应用容器。
- 后端门禁：`TZ=UTC go test -tags=unit ./...`、`TZ=UTC go test -tags=integration ./...`、`TZ=UTC go vet -tags=unit ./...` 和生产构建通过；`golangci-lint v2.9.0` 为 `0 issues`，`govulncheck` 在实际调用路径中发现 `0` 个漏洞。
- 前端门禁：Vitest 全量 `201` 个测试文件、`1386` 项用例通过；`vue-tsc --noEmit`、ESLint、pnpm frozen install、生产依赖审计例外校验和生产构建通过。构建仅保留既有动态/静态混合导入和大 chunk 提示。
- 发布版本：`backend/cmd/server/VERSION` 更新为 `0.1.228`；GitHub Release 与 GHCR 继续只发布 `linux/amd64`。

## v0.1.227 发布验证

- 生图链路收口：Web 创作台统一使用上游异步 Images API，不再维护 fork 自建任务执行器和双轨归档运行时；管理端改为只读浏览异步图片前缀中的对象，保留前缀隔离、分页、预览和下载能力。
- Web Console 可靠性：生成结果写入浏览器 Cache Storage；对象存储未配置 CORS 时降级为预签名直链展示，且不把签名持久化到本地会话。部署文档补充桶 `GET`/`HEAD` CORS 要求。
- 调度成本口径：明确不支持上游倍率探测的 API Key 账号继续使用每美元人民币成本，但先按可热更新的美元兑人民币基准汇率换算为与上游倍率一致的无量纲值；默认汇率为 `7.2`，修改后触发调度快照重建。
- 后端门禁：`TZ=UTC go test -tags=unit ./... -count=1`、`TZ=UTC go vet -tags=unit ./...`、integration 测试、`golangci-lint v2.9.0` 均通过；`govulncheck` 在实际调用路径中发现 `0` 个漏洞。
- 前端门禁：Vitest 全量 `196` 个测试文件、`1360` 项用例通过；`vue-tsc --noEmit`、ESLint、frozen install、生产依赖审计例外校验和生产构建通过。
- 发布版本：`backend/cmd/server/VERSION` 更新为 `0.1.227`；GitHub Release 与 GHCR 继续只发布 `linux/amd64`。

## v0.1.163 合并验证

- 冲突处理：共 20 个冲突路径，含 5 个 modify/delete；分组管理、Anthropic passthrough、OpenAI 转发/调度/错误处理等拆分文件语义已移植到 fork 聚合模块，未恢复已删除文件。
- 后端：`TZ=UTC go test -tags=unit ./... -count=1` 全量通过；`TZ=UTC go vet -tags=unit ./...` 通过。重点覆盖分组推理策略、API Key 快照 v17、Grok compact/工具协议与策略 403、hosted image token、强制缓存计费、调度器元数据及 Redis ACL。
- 前端：Vitest 全量 `201` 个测试文件、`1386` 项用例通过；`vue-tsc --noEmit`、ESLint、pnpm frozen install 和生产构建通过。构建仅保留既有动态/静态混合导入和大 chunk 提示。
- 保留性：账号工具菜单继续显示自动倍率探测设置，日/周/月订阅类型、人民币支付与升级抵扣保持可用；签到、运营中心、人民币成本、账号归档、Web 创作台、生图管理和 Ops 生图 Avg 关键入口均保留。部署镜像仍指向 fork，`VERSION` 保持 `0.1.227`。

## v0.1.162 合并验证

- 冲突处理：共 31 个冲突路径，含 4 个 modify/delete；设置 handler/service 与 OpenAI response handling 等上游拆分语义已移植到 fork 聚合模块，未恢复已删除文件。
- 后端：重新生成 Wire 依赖注入代码；`go test ./...` 全量通过，重点覆盖入口 IP 设置、动态图片存储、异步任务、OpenAI/Codex/Grok、运营报告和订阅剩余天数。
- 前端：Vitest 全量 `194` 个测试文件、`1369` 项用例通过；`vue-tsc --noEmit`、ESLint 和生产构建通过。账号工具菜单新增自动倍率探测翻译覆盖，长标签布局保持控件可见。
- 安装与发布：pnpm 11 frozen install 通过，安全 overrides 与 lockfile 对齐；`backend/cmd/server/VERSION` 更新为 `0.1.226`，部署和在线更新仓库继续指向 fork。
- 保留性：签到、运营中心、人民币成本、账号归档、Web 创作台、生图管理、Ops 动态直方图和生图 TTFT 入口均保留；转发 IP 信任继续默认关闭。
- 全面审核修复后验证：后端 `TZ=UTC go test -tags=unit ./... -count=1` 与 `TZ=UTC go vet -tags=unit ./...` 全量通过；动态图片存储快照、故障恢复及 Grok 协议边界专项通过 `-race`。前端 Vitest `195` 个测试文件、`1373` 项用例通过，`vue-tsc --noEmit`、ESLint 与生产构建通过；构建仅保留既有动态导入和 chunk-size 提示。

## v0.1.159 + v0.1.160 + v0.1.161 合并验证

- 冲突处理：共 53 个冲突路径，其中 43 个内容冲突、10 个 modify/delete；上游拆分文件行为继续移植到 fork 聚合模块，未恢复已删除的拆分文件。
- 后端专项：API Key 入口保护、Prompt Audit 路由覆盖、Grok media、过期订阅续期、运营设置快照、Responses 流读取错误和 WS passthrough 生命周期用例通过。
- 前端专项：运行时中英文键集合完全对称，截图涉及的 `admin.accounts.columns.upstreamBillingRate` 与 `admin.accounts.upstreamBilling.notProbed` 可正确翻译；账号主页安全链接、上游倍率提示/排序和 Prompt Audit 模块化语言包回归通过。
- 部署与保留性：Docker 跨架构构建缓存和 Redis 持久化参数修复已合入；GHCR/更新仓库仍指向 fork；签到、运营中心、人民币成本、账号归档、Web 创作台和生图管理关键入口仍存在。
- 发布版本：`backend/cmd/server/VERSION` 更新为 `0.1.225`。
- 全量验证：后端 `TZ=UTC go test -tags=unit ./... -count=1`、`TZ=UTC go vet -tags=unit ./...` 全量通过，并对 Prompt Audit 配置重载、异步图片恢复及有界准入执行定向 `-race`；`golangci-lint v2.9.0` 为 `0 issues`。前端使用 pnpm 9 frozen install 后，Vitest 共 `192` 个测试文件、`1356` 项用例通过，`vue-tsc --noEmit`、ESLint 与生产构建通过；生产依赖审计例外校验通过。Docker Compose 使用校验占位环境变量完成配置解析。

## v0.1.157 + v0.1.158 合并验证

- 冲突预检：`git merge-tree` 确认 68 个冲突，其中 50 个内容冲突、18 个 modify/delete；按 fork 差异台账逐项移植上游拆分文件语义。
- 后端：补齐聚合文件覆盖上游拆分文件后遗漏的异步生图任务鉴权、倍率自省、审计/step-up 路由、Grok OAuth 凭证换号、Responses/WS failover、首帧超时、图片 JSON keepalive、上游成本调度设置等语义；`TZ=UTC go test -tags=unit ./... -count=1` 全量通过。
- 前端：`vue-tsc --noEmit` 通过；账号复制、上游计费探测、审计日志入口、i18n 编译和高级调度 fork 文案的 46 项定向测试通过；全量 Vitest 共 `182` 个测试文件、`1299` 项用例通过，生产构建通过。
- 保留性检查：签到、运营中心、人民币成本、账号归档、Web 创作台、生图管理及 Ops 生图 Avg 关键入口仍存在；账号页同时展示上游复制/计费探测与 fork 归档能力。
- 合并后全面审核修复：恢复用户 TOTP step-up 路由及账号/代理/备份/运营导出的前端挑战链，下载类 Blob 错误会先还原结构化 step-up code；并发敏感操作复用同一个进行中 step-up Promise，避免 resolver 覆盖导致请求永久挂起。fork `/admin/operations/export` 同步纳入 step-up 与敏感读取审计。无 `sid` 旧 JWT 按 token 指纹隔离授权；密码、密码 + TOTP、OAuth、OAuth + TOTP 登录审计均补齐 actor 和真实认证方式，OAuth 绑定的 TOTP challenge 在密码确认后即记录实际用户与 `password`，LinuxDo 新用户快捷 callback 只在成功确认 actor 后记 OAuth 审计且整段省略 `code/state` 查询串。运行时中英文单体语言包同步提供筛选文案；账号复制幂等键按管理员隔离；普通与 Spark 影子账号均展示实际 OpenAI `auth_mode`。审计清空使用 advisory 写屏障，并在取锁后以数据库时钟生成水位，将 `TRUNCATE + 留痕` 放在同一事务；只有事务内同步留痕的 `extra.clear_watermark=true` 可推进水位，失败 TOTP/失败清空请求不会误删排队日志。
- OpenAI/WS 审核修复：Agent Identity 及其 Spark 影子账号的 ctx-pool、WS v2 direct、WS v2 passthrough 均支持空 bearer、逐次握手 assertion 刷新和 invalid-task 单次自愈，shadow 恢复先解析母账号再更新 task；Responses Lite WS 恢复工具载体规范化，Grok 图片意图恢复平台感知；HTTP bridge 与 WS 直连统一对 dial/error/failed/incomplete 终态执行瞬时冷却并把真实终态写入 usage 结果。Agent Identity Responses、Chat、Messages、`count_tokens`、HTTP passthrough、SSE 和 WS v2 错误在解析、Ops 记录及下游转发前完成凭证脱敏；shadow 母账号解析失败时 fail-closed，旧非流式 helper 也只返回通用安全错误体。流式 shadow 每请求只解析一次母账号，task 恢复后刷新请求级凭证快照；WS close/read/relay 错误和 `count_tokens` transport/read 错误均先按原始错误分类，再使用安全副本写日志、Ops、hooks 和下游响应。发布 lint 复核还按 v0.1.158 原位恢复了 Messages 路径遗漏的 Grok Free function-tool cache route，并删除已由 v158 拆分文件接管的旧 passthrough/streaming dead code。
- 异步图片与运行时审核修复：上游图片 URL 仅允许 HTTPS，下载前和每次重定向校验公网地址，默认 transport 在建连前固定已校验 IP 以阻断 DNS rebinding；允许通用二进制 MIME，但最终必须通过真实图片魔数校验。任务完成和失败写回使用独立有界 context 与 watchdog，Redis 以原子 `processing -> completed|failed` CAS 保证终态不可逆；每次完成尝试使用唯一对象 key，并记录已上传 key。多图部分失败、CAS 前置失败和明确 CAS 落败会补偿删除；Transition 返回错误属于提交结果未知，使用独立 5 秒预算重读终态：同一 candidate 已完成则保留并视为成功，其他终态才清理，仍为 processing 或无法确认时保留对象交由生命周期清扫，避免把已提交完成任务引用的对象误删。内容审核 worker 改复用运行时快照，session binding 设置增加 singleflight + TTL 缓存并在设置更新时立即刷新，避免每个 JWT 请求和每个 worker 空轮询都访问数据库。
- 全面审核修复后验证：后端全量 `TZ=UTC go test -tags=unit ./... -count=1` 通过，`golangci-lint v2.9.0` 为 `0 issues`；前端 Vitest `183` 个测试文件、`1304` 项用例全量通过，ESLint、`vue-tsc` 与生产构建通过；三组子代理复核及主代理交叉审查提出的管理面、OpenAI 网关、异步图片和前端/fork 保留性问题均已逐项修复并补回归覆盖。
- 再次深审修复：Agent Identity 请求统一绑定母账号、实际发送的 task ID 与请求级 redactor，shadow 并发恢复只对失败 assertion 的 task 做 CAS，流式 terminal envelope 及 scanner/read 错误均先脱敏；Grok 原生 cache 工具注入从“所有 OAuth”收紧为已确认 Free 账号，付费、未知和 API Key 请求只写 cache identity。异步生图任务在 Redis 私有记录中持久化待确认对象 key，失败终态 CAS 获胜后删除并清空清单，`PutObject` 结果不明确和部分多图失败也补偿删除唯一尝试 key；session binding 缓存以 generation 阻止 inflight 旧查询覆盖管理员新设置。备份页按统一顶层 `status` 识别 409。当时曾明确 Web Console 前端 `/console` 与 fork 后端 `/web-console/image-tasks` 的路由边界；该 fork 路由现已删除并改用上游异步 Images API。
- 深审补强修复：Agent Identity 的安全错误副本不再保留可 `Unwrap`/`errors.As` 取回的原始敏感 cause，scanner/WS 等路径先使用原始错误完成分类，再仅向日志、hooks 与下游传播脱敏文本；请求级 redactor 会动态绑定实际 Authorization 中发送的 task ID，并通过同一请求上下文复用于 HTTP/SSE 全生命周期。异步生图会先下载并生成完整唯一 key 清单、先以 Redis CAS 持久化待清理对象清单、再执行首个 S3 `PutObject`；不明确的 Put 延迟重复删除，失败任务轮询改为按 task 去重的后台有界清理，S3 故障不再把 GET 阻塞至 15 秒。session binding 的 generation 检查、读取方 cache store 与管理员刷新发布使用同一互斥锁，封闭 generation 增长与新值写入之间被旧查询抢占的窗口。
- 深审补强验证：敏感 error 的 `Unwrap`/`errors.As` 隔离、on-wire task ID 脱敏、图片上传前清单持久化、轮询后台清理和 session binding 并发测试通过，并对新增并发用例执行 `-race`；最终态后端全量 `TZ=UTC go test -tags=unit ./... -count=1` 通过，`golangci-lint v2.9.0` 为 `0 issues`。前端 Vitest `183` 个测试文件、`1305` 项用例、ESLint、`vue-tsc --noEmit` 和生产构建继续通过，仅保留既有构建提示。
- 再次深审修复：Agent Identity 锁内重读以数据库最新认证模式为准，重读失败或认证模式已变化时禁止旧凭据快照回写；OpenAI `http_bridge` 对 `invalid_task_id` 在输出客户端错误前执行一次 task 恢复、刷新 assertion 并重试。异步图片存储的启动生命周期探针限制为 15 秒，且仅接受真正覆盖生成 key 的无过滤或前缀规则，Tag/Size/And 规则不再被误判为全量覆盖。
- 再次深审修复后验证：`TZ=UTC go test -tags=unit ./... -count=1` 全量通过，`golangci-lint v2.9.0` 为 `0 issues`；前端 Vitest `183` 个测试文件、`1305` 项用例通过，ESLint、`vue-tsc --noEmit` 与生产构建通过。构建仅保留既有的动态导入和 chunk-size 提示。

## v0.1.153 合并验证

- 后端：修复支付 handler 测试调用与上游构造函数签名漂移后，`TZ=UTC go test -tags=unit -count=1 ./...` 全量通过。
- OpenAI/Grok：模型映射、Grok Chat/Responses bridge、Responses Lite 工具兼容专项测试通过；保留 fork 原生 Responses 路由与严格优先级诊断。
- 前端：`vue-tsc --noEmit`、账号状态/密钥使用/价格配置专项 Vitest 和生产构建通过。
- 部署：保留 `.env` 权限加固，不引入上游仅适配 Apple Container、`linux/arm64` 和官方镜像的部署入口；fork 继续维持 `linux/amd64` 发布口径。
- 合并后审核修复：将 v0.1.153 新增文案补入 fork 实际加载的中英文单体语言包；恢复站点 Logo、文档 URL 安全过滤和侧栏滚动位置持久化；补齐 Gemini 批量生图配置、平台动态价格提示与对应回归测试。
- Grok 错误处理：`/v1/messages` 上游错误统一经过 Grok 专用限流策略，并在 failover 错误中保留响应头；新增 429 `Retry-After` 回归测试。
- 二次审核修复：`/v1/alpha/search` 接入 fork 内容审计和 cyber 会话屏蔽，审计输入同时覆盖 Responses `input` 与 `commands.search_query[].q`；恢复 pool-mode 的同账号重试次数与取消语义，并补充 handler 级阻断、重试回归测试。
- 三次审核修复：Alpha Search 上游 `cyber_policy` 现复用 fork 风控记录、通知、用量与会话屏蔽写入链，body `id` 作为该端点的显式会话键 fallback；非 failover 错误保持默认原样透传，但接入错误规则和 Ops 上游上下文，failover 尝试补记 Ops 事件并保留诊断响应头。
- 四次审核修复：cyber 会话屏蔽改为使用独立短超时、在异步落库/邮件/计费前同步写入，避免立即重试抢跑或共享 context 超时后丢失；Alpha Search 错误规则改为先于账号冷却副作用匹配，规则改写响应在 Ops 中标记为非原样透传。
- 五次审核修复：Alpha Search 非 failover 错误复用按端点上限读取的完整响应体，避免共享错误处理再次按默认 512 KiB 日志读取上限截断客户端响应；日志与 Ops 明细仍独立按配置截断。
- 六次审核修复：补充 cyber 会话屏蔽运行时设置的 deadline 回归覆盖，并同步更正 Alpha Search 的 2xx、3xx、普通错误与 failover 返回值契约注释；最终并发等待策略见下一条。
- 七次审核修复：cyber 会话屏蔽运行时设置的 singleflight 等待改为 `DoChan` + 调用方 context 选择，首调用者和重复调用者均按自身 deadline 返回；共享刷新继续使用独立 5 秒上限，短调用不会中止刷新或污染缓存，并补充两类并发时序回归测试。同步安全门未写入时在 30 秒审计链内使用独立 7 秒预算做一次幂等补写，避免超时路径永久丢失屏蔽且不耗尽后续审计任务时间。
- 发版前 gate 修复：Alpha Search Ops 事件测试改用显式 `Get + comma-ok` 类型断言；恢复 fork 在 `v0.1.221` 前已执行的 Grok 清理策略，移除上游合并重新带回但未接入真实路由的 `forwardGrokResponses` 草稿及其专用测试，避免以 lint 豁免掩盖死代码。
- 修复后验证：前端 Vitest `161` 个测试文件、`1088` 项用例全量通过，`vue-tsc --noEmit`、ESLint 与生产构建通过；后端 `TZ=UTC go test -tags=unit -count=1 ./...` 全量通过。

## v0.1.150 合并验证

- 后端：支付 lease/恢复、订阅配额、OpenAI reasoning/compact/cache 专项测试通过；修复 handler 测试 stub 接口漂移后，`TZ=UTC go test -tags=unit ./...` 全量通过。
- 合并后审核修复：新增 stale lease 独立订阅事务回滚、升级目标创建失败回滚来源撤销、批量配额原子失败不部分重置测试。
- 二次全面审核修复：新增升级来源唯一占用与取消释放、历史半完成升级恢复、重复占用已支付订单失败归档、重复软删除拒绝，以及 Anthropic -> Responses/Chat cache creation 明细透传测试。
- 前端：`vue-tsc --noEmit`、路由 `feature-access.spec.ts` 和生产构建通过。
- 路由守卫仅在公共设置明确返回 `false` 时禁用 payment/risk control，Web 创作台仍由 `web_console_enabled` 控制。

## 后续维护流程

每次同步上游或做大功能迭代时，按下面顺序维护本文：

1. 更新上游 release/main 引用，并记录新的基线 commit。
2. 先跑无副作用对比：

```bash
git log --oneline --left-right --cherry-pick HEAD...refs/remotes/upstream/main
git diff --stat HEAD..refs/remotes/upstream/main
git diff --name-status HEAD..refs/remotes/upstream/main
git merge-tree --write-tree HEAD refs/remotes/upstream/main
```

3. 若涉及本文核心 6 项，先在对应章节补充影响点，再合并代码。
4. 合并后至少检查：

```bash
cd backend && go test -tags=unit ./...
pnpm --dir frontend exec vue-tsc --noEmit
pnpm --dir frontend run build
```

5. 对高风险模块补充专项验证：

- 签到：签到资格、预算耗尽、余额记录、运营中心导出。
- 运营中心：路由权限、筛选分页、导出字段。
- 成本核算：账号 `total_cost_cny`、dashboard 聚合、今日实际成本。
- 账号归档：默认列表过滤、调度排除、批量归档/取消归档。
- Web 创作台：生图、任务轮询、刷新恢复、会话删除；对话模式已移除。
- 生图管理：资产鉴权、分页、清空终态归档、对象存储失败重试。

## 快速定位命令

## v0.1.181 候选同步记录（2026-08-25）

- 上游基线：`upstream/v0.1.181`（`3af5443b224823ae507a50c7b113aa50604409c8`）。
- 已保留 fork 的签到、运营中心、成本核算、账号归档、Web 创作台、生图管理，以及 Responses/WS/透传兼容行为。
- Ent 既有 schema 与已上线 fork 基线（`0d939797ab875c620bcb7ed4baf5c068f7fd68c5`）无差异。
- 候选新增迁移为插件安装/绑定表及 `artifact_data` 字段（`229_plugins.sql`、`230_plugin_artifacts.sql`），属于向后兼容的加法变更。
- 当前状态：候选 service 全量测试仍有 49 个失败用例，尚未具备替换 `main` 的发布条件；已收敛 DeepSeek client tools、Responses bare-error 状态机、Grok Chat/Responses 默认模型分流等兼容回归。

```bash
# 查看 fork 自有提交
git log --oneline --right-only --cherry-pick refs/tags/upstream/v0.1.153^{}...HEAD

# 按关键词找功能提交
git log --oneline --grep='签到\|运营\|成本\|归档\|创作台\|生图' --regexp-ignore-case

# 查看与上游 release 的文件差异
git diff --name-status refs/tags/upstream/v0.1.153^{}..HEAD

# 查看某个功能的代码入口
rg -n 'daily_checkin|web_console|image_generation|archived_at|total_cost_cny|OperationsCenter'
```
## 2026-08-26 上游 v0.1.181 候选分支

- 候选基于已上线 fork `0d939797ab875c620bcb7ed4baf5c068f7fd68c5`，合入上游 `v0.1.181`；保留签到、运营中心、成本核算、账号归档、创作台、生图管理、Responses Lite、高级调度、图片/WS 计费、插件扩展等 fork 能力。
- 上游拆分文件继续按 fork 的聚合模块布局承载；新增插件能力仅增加迁移 `229_plugins.sql`、`230_plugin_artifacts.sql`，与已上线 fork 表结构为加法兼容，未修改或删除既有列、索引和约束。
- 针对 OpenAI Responses/Codex/Grok WebSocket、compact、service tier、隐私调度、配额 singleflight、HTTP bridge 拒绝字段重试等上游行为完成定向回归。

### 候选验证

- 通过：`go test ./... -count=1`、完整 `internal/service` 测试、迁移与 repository schema 定向测试、`go build ./...`、`pnpm exec vue-tsc --noEmit`、`pnpm run build`、`git diff --check`。
- 已修复旧调度器与高级调度设置缓存隔离、load-batch 诊断路径及公开插件设置注入字段；服务包全量回归稳定通过，候选具备替换 `main` 的条件。
# 成本口径收敛（upstream/v0.2.8）

- 保留 OAuth 账号的 `total_cost_cny` 手工成本输入；账号页按当前用量窗口和官方标准计费量推导窗口成本。
- API Key 账号不再读取“每刀成本”或人民币成本账本，账号页显示用户实际扣费、账号实际成本计算出的“利润｜利润率”。
- Dashboard 在当前查询窗口内汇总 API Key 用户实际扣费、账号实际成本，并返回利润及利润率字段；账号成本统一使用已解析的 `COALESCE(account_stats_cost, total_cost)`，不再重复乘 `account_rate_multiplier`。`account_rate_multiplier` 仅用于用户扣费、配额和账单口径。
- 默认 Dashboard 的 API Key 累计利润改由日聚合读取；迁移 `242_add_api_key_dashboard_profit.sql` 重置水位并按原始日志保留期回填。保留期外已清理的旧日志无法重建 API Key 分类利润，迁移前这部分历史值不计入累计利润，直到对应旧日聚合自然过期。
- 账号页成本列明确区分口径：API Key 显示今日利润及利润率，OAuth 显示累计手工成本；不再用今日估算值缩放累计人民币成本。
- 删除 API Key 每刀成本字段、累计成本账本、成本增量表、成本快照及调度器成本信号；Dashboard 回到官方的用户实际扣费、账号实际成本和标准计费三类字段。
- `241_remove_fork_cost_ledgers.sql` 仅清理 fork 专属账本结构，保留官方 usage 聚合表及 OAuth 手工成本字段。
- 发版门禁修复：清理 migration 241 后已无执行入口的成本账本维护与历史回填实现，保留账号成本变更后的 Dashboard 快照刷新接口。渠道定价补齐音频、视频和推理档位传递；Simple Mode 的 API Key 窗口限额仅在显式启用时累计，不向用户扣费。
- 兼容回归修复：DeepSeek Responses 图片工具输出、Kimi 无状态请求、Claude Opus 5.5 参数校验、模型回写、上游错误状态别名和分组调度回退恢复预期行为；内容审核的提醒片段分别按语义与关键词口径处理，避免提醒文本进入语义审核或本地关键词漏检。

### 2026-10-09 发布安全基线补充

- 为修复发布安全扫描确认的 Go 标准库与 HTTP/2 可达漏洞，构建基线升级到 Go 1.27.2，`golang.org/x/net` 升级到 v0.60.0；CI、Release、安全扫描版本断言与三个 Dockerfile 同步更新。同步上游时必须保留该安全版本下限。
- Go 1.27.2 导出数据格式需要 `golang.org/x/tools v0.50.0` 和 `golangci-lint v2.14`，保留 Ent schema 加载与 lint 检查，禁止跳过兼容性失败。
- HTTP/2 兼容适配暂保留 x/net 的 h2c、独立 PING 保活与 GoAwayError；lint 仅对指定兼容文件中的 http2 弃用告警豁免，其余检查保留。内容审核陈旧管理员缓存回退测试在刷新锁内初始化，避免后台 worker 首次快照与测试设置竞争。

### 2026-11-17 用量日志批量写入列对齐修复

- fork 聚合 `usage_log_repo.go` 的两条批量写入 SQL 自 `6c720356f`（补齐 `upstream_request_id`）起列清单不一致：best-effort 的 `WITH input (...)` 漏列 `upstream_request_id`，同步批量 `inserted` CTE 的 `SELECT ... FROM input` 也漏选该列。Postgres 每批都报错，best-effort 退回 `execUsageLogInsertNoResult` 逐条写入，同步批量则静默退回 `createSingle`，数据没有丢，但写库次数翻倍，日志也有大量噪音。现已补齐两处列。
- `usage_log_repo_insert_shape_unit_test.go` 以 `execUsageLogInsertNoResult` 的 INSERT 列为基准，断言两条批量 SQL 的 CTE、INSERT、SELECT 列清单逐项一致，每个 VALUES 行的占位符连续，类型转换与 `usageLogInsertArgTypes` 位置一一对应。集成测试直接执行多行批量 SQL，不经过 flush 的逐条退回逻辑。同步上游或新增 `usage_logs` 列时必须保持这两项测试通过。

### 2026-11-17 v0.2.41 发版安全基线补充

- v0.2.41 首个候选 `0ddceb705` 的 CI 已触发，但 Security Scan 被 11-02 之后新披露的可达漏洞拦下：`GO-2026-6859`（`net/http`，修复版本 go1.27.4）、`GO-2026-6888`（`andybalholm/brotli`，修复版本 v1.2.7）、`GO-2026-6865`（`klauspost/compress`，修复版本 v1.20.2）。
- 构建基线升级到 Go 1.27.4：`backend/go.mod`、CI、Release、Security Scan 的版本断言和三个 Dockerfile 一起更新；`brotli` 升级到 v1.2.7，`klauspost/compress` 升级到 v1.20.2。同步上游时必须保留这些安全版本下限，不新增扫描豁免。

## 2026-11-10 用户侧邀请返利有效期

- 用户邀请返利页在邀请用户列表标题下展示返利有效期天数，数据来自现有全局 `affiliate_rebate_duration_days` 设置；`0` 显示为永久有效，不改变返利计算、配置或旧 API 字段。
- `/api/v1/user/affiliate` 详情新增 `rebate_duration_days` 响应字段，属于向后兼容的加法字段；旧客户端可忽略。
