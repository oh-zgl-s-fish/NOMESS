# NOMESS（清爽刮削）

<img src="web/assets/nomess/icon-256.png" alt="NOMESS 图标" width="128" align="right">

**NOMESS** — 自托管音乐元数据提取与清理服务。  
**NOMESS** is Not Only a Metadata Extraction and Scrubbing Service.  
**NOMESS** 不止是一个元数据提取与清理服务。

当前版本：**1.1.1**  
许可证：[MITNC-1.1](LICENSE)（MIT + No Capture；`NC` 是 **No Capture**，不是 NonCommercial）

NOMESS 读取本地曲库，按需从网易云音乐、QQ 音乐、酷狗、咪咕、MusicBrainz、Cover Art Archive、LRCLIB 等来源检索标签、封面和歌词候选。所有上游适配器都是 YAML；匹配、评分、审核、写入和回滚由 Go 后端负责，Web 控制台是不依赖框架的原生静态页面。

## 特性

- **三条独立字段链**：标签、封面、歌词分别搜索、匹配、审核和写入，不互相覆盖。
- **用户选择后写入**：候选先展示，用户接受后才交给 worker；写入前备份，写后回读验证，验证失败自动回滚，保留 undo。审核驳回后该曲从待审核移入 `已驳回`，不再进入定时/全局自动刮削；只有从待审核队列进入曲目时，标签编辑表单的 `保存并写入` 左侧才显示红色 `驳回`，可整曲驳回当前自动结果并停止后续自动刮削；从普通曲库进入不显示该按钮。文件被外部修改时会先二次确认，确认后才按当前文件继续写入；批量/单曲驳回后不再显示待驳回入口。打开曲目详情时若磁盘文件签名已变化，会先自动刷新该曲的内嵌/标签状态，避免外部嵌入后仍显示“内嵌：无”。
- **缺什么先找什么**：打开曲目时只为缺失且没有候选的字段自动检索；已有字段不自动重扫，也不自动写入。
- **加权曲库体检**：标题、艺人、专辑、封面、歌词合计 80%，专辑艺人、年份、流派、曲号、碟号合计 20%。
- **低资源、无外部运行时**：单个 Go 二进制 + SQLite（WAL）+ 本地静态前端；不使用 CDN、外部字体或前端框架。
- **来源与代码解耦**：上游请求、字段映射和测试 fixture 都在 [NOMESS Adapters](https://github.com/oh-zgl-s-fish/NOMESS-adapters) 子模块；格式变化优先改 YAML，不改 Go。
- **控制台能力**：曲库浏览、候选对比、封面/LRC 预览、任务队列、写入历史与撤销、来源健康、运行记录、统计大屏、保存视图和服务端界面配置档。曲库列表支持勾选多首后 `批量驳回`。
- **登录态持久**：token 只提交一次；之后是 `HttpOnly`、`SameSite=Strict` 的签名 cookie，服务重启不需要重新登录。

## 工作方式

```text
本地音频
   │  扫描标签、内嵌封面、内嵌歌词（只读）
   ▼
SQLite catalog（曲目 / 专辑 / 候选 / 决策 / 统计）
   │
   ├─ 标签链 ── 搜索 / 匹配 / 候选审核
   ├─ 封面链 ── 搜索 / 匹配 / 外部 cover.*
   └─ 歌词链 ── 搜索 / 匹配 / 同名 .lrc
                    │
              用户接受候选
                    ▼
             worker 写入 + 备份
                    │
             回读验证 ──失败──► 自动恢复备份
                    │
                  成功 → 历史 / undo
```

- 自动刮削只补空；候选不会直接写文件。定时任务每天执行增量扫描和自动刮削；曾经驳回候选的曲目会被自动刮削跳过。
- 写入支持 FLAC/MP3 标签；自动刮削对 FLAC/MP3 优先把封面、歌词也嵌入音频标签。手动封面/歌词提供 `保存`（嵌入音频标签）和 `另存`（外部 `cover.*` / `.lrc`）两个按钮。M4A/OGG/Opus 当前只读。
- 服务默认只监听 loopback；需要直接绑定 LAN 时显式设置 `server.allow_non_loopback=true`，同时保留鉴权。

## 快速开始

要求 Go 1.27。首次克隆需要带上适配器子模块：

```bash
git clone --recurse-submodules https://github.com/oh-zgl-s-fish/NOMESS.git
cd NOMESS

go test ./...
go vet ./...
go build -o nomess ./cmd/lyra
```

准备本地配置：

```bash
cp config.example.toml config.toml
# 修改 [library] roots、[server] data_dir / token_file / web_dir / listen
# 本地使用子模块时：rules.dir = "adapters"
./nomess --config config.toml rules check
./nomess --config config.toml scan
./nomess --config config.toml serve
```

首次启动会生成随机 token（文件权限 0600），没有默认口令。登录后使用该 token，浏览器会保存签名 cookie。`serve` 只负责页面和入队；真正的写入由 worker 执行。

## 适配器规则

适配器独立维护在：

- 仓库：[oh-zgl-s-fish/NOMESS-adapters](https://github.com/oh-zgl-s-fish/NOMESS-adapters)
- 主仓库路径：`adapters/`（Git submodule）

```bash
# 主仓库已 clone 时
git submodule update --init --recursive

# 或独立开发适配器
git clone https://github.com/oh-zgl-s-fish/NOMESS-adapters.git
```

当前包含网易云、QQ、酷狗、咪咕、MusicBrainz、Cover Art Archive、LRCLIB 的 YAML 规则及 fixture。规则不包含 Go 代码、Cookie、token 或真实曲库路径；需要凭据时使用主程序的 `secrets_file`，该文件不入 Git。

适配器支持 `rules check`、`rules test <id> --section search` 等本地验证。上游接口变化时，优先在适配器仓库修 YAML 并补 fixture。详见 [NOMESS-adapters README](https://github.com/oh-zgl-s-fish/NOMESS-adapters/blob/main/README.md)。

## 安全与写入模型

- 曲库写入只能由 worker 执行；Web `serve` 进程本身不写音频。
- 每次写入先备份，再写临时文件、回读验证标签/封面/歌词和音频区哈希；失败自动恢复，恢复失败会告警并保留现场。
- 用户可在历史页撤销已验证且未撤销的决策。
- 生产部署需要考虑曲库属主：服务运行用户应与曲库属主一致，避免标签重写改变文件属主；不要直接 `chown` 真实曲库。
- 生产主机、真实曲库路径、token 和登录凭据不写入仓库。

## 检查与验证

```bash
go test ./... -count=1
go vet ./...
go build -o nomess ./cmd/lyra
./nomess --config config.toml rules check
./nomess --config config.toml doctor --live
```

`doctor --live` 会实际请求已启用的来源；不要把真实凭据写入命令历史或仓库。首次上生产前，先在真实曲库副本上验证扫描、少量写入、回读验证和 undo。

## 文档

- [HTTP API 契约](docs/API_CONTRACT.md)
- [来源优先级与三链](docs/SOURCE_PRIORITY.md)
- [配置档与主题 schema](docs/PROFILE_SCHEMA.md)
- [部署说明](deploy/README.md) — systemd/cron 模板与生产路径约定
- [配置示例](config.example.toml)
- [NOMESS Adapters](https://github.com/oh-zgl-s-fish/NOMESS-adapters)

## 当前状态

- 版本 1.1.1；来源验证、个性化、国外源/三链优先级已实现。
- 生产实例已运行在 NAS 的真实曲库上；已安装每日 04:17 的增量扫描 + 自动刮削 cron（预算 200，jitter 30m）。生产主机、路径和 token 保留在运维侧。
- 扫描覆盖：2,523 首 / 1,828 专辑；封面 2,522/2,523，歌词 2,501/2,523；当前加权体检 89.8%。
- candidate 审核、驳回、三个独立候选卡片、缺失字段自动候选检索、手动字段检索均已实现。驳回候选会把曲目移出待审核并标为 `已驳回`，待审核计数随之减少；定时/全局自动刮削后续跳过该曲。标签编辑表单还有独立的红色 `驳回` 按钮，曲库列表可勾选后 `批量驳回`。
- 已知限制：
  - AcoustID 默认关闭，未在本机 live 验证；需要 API key / fpcalc。
  - M4A/OGG/Opus 只读；FLAC/MP3 支持标签写入。
  - 真实 Navidrome/生产曲库写入与回滚验收尚未完成；生产 cron 已安装，首次定时执行尚未完成。
  - 源规则从独立适配器仓库加载，上游接口变化时以适配器 YAML 为准。

## License

本项目采用 [MITNC-1.1](LICENSE)（MIT + No Capture，source-available，非 OSI Open Source；许可文本基于 [the-shop/mitnc](https://github.com/the-shop/mitnc)）。  
`NC` 表示 **No Capture**，不是 Creative Commons NonCommercial；商业使用、fork 和转售对非 Excluded Party 仍然开放。完整条款以 [LICENSE](LICENSE) 为准。

## Git

- 主仓库：<https://github.com/oh-zgl-s-fish/NOMESS>
- 适配器子模块：<https://github.com/oh-zgl-s-fish/NOMESS-adapters>
- 默认分支：`main`
- 不要把 Cookie、token、签名盐、账号信息或真实曲库路径写入仓库。

---

本文档由 DeepSeek Harness (dsh) 协助查证、撰稿、排版与自检：

[![](https://img.shields.io/badge/powered_by-dsh-4D6BFE?style=flat-square&logo=deepseek&logoColor=white)](https://github.com/deepseek-ai/deepseek-harness)
