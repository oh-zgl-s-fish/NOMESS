# NOMESS（清爽刮削）部署说明

> **2026-12-26 NAS 生产已部署（NOMESS 1.0）**：生产服务使用真实曲库，部署主机/路径/token 不写入公开仓库。服务用户需与曲库属主一致，以下模板只作通用参考；不要用模板覆盖实际生产配置/unit。

这些文件只是 M4 交付物，**没有在当前机器上安装、enable 或启动**。用户确认上线前不要执行下面的安装步骤。

## 目录假设

- 二进制：`/usr/local/bin/nomess`（模板旧路径为 `/usr/local/bin/lyra`）
- Web 控制台：`/opt/lyra/web`（NOMESS 沿用该部署路径）（**不编译进 Go**；运行时从 `server.web_dir` 读取）
- 配置：`/etc/lyra/config.toml`（路径沿用，内容已更新为 NOMESS）（从 `config.example.toml` 复制并核对）
- 数据：`/var/lib/lyra`（路径沿用）（`nomess` 可写，0700）
- 曲库：`/srv/music`（`lyra` 可写）
- 系统用户：`nomess`（NAS 生产按曲库属主运行）

## 上线前检查

1. 在真实曲库的**副本**上先跑 scan / 少量写入 / 验证 / undo；不要先动 `/srv/music`。
2. 确认 `lyra` 用户对曲库和 `/var/lib/lyra` 的权限；不要把服务跑成 root。
3. 安装并确认 `nomess notice show` / `notice accept --yes`（或网页首次确认）；未确认前写入会被拒绝。
4. 将实际源规则 YAML 放到 `rules.dir`（文件目录与 Git 无关）；运行 `nomess rules check`。
5. 单元里包含 `/srv/music` 写权限是为了按需 worker；如果只想让 cron 写，把 `auto_worker=false` 并从 `ReadWritePaths` 去掉曲库，由 `nomess.cron` 执行全部写入。
6. `MemoryMax=192M` / `CPUQuota=50%` 是 serve（含按需 worker）的硬限；cron worker 不在同一 cgroup，若要硬限用 `systemd-run` 或独立 unit。

## 安装模板（未执行）

```bash
sudo install -D -m 0755 /path/to/nomess /usr/local/bin/nomess
sudo install -d -m 0755 /opt/lyra/web
sudo cp -a web/. /opt/lyra/web/
sudo install -D -m 0755 deploy/lyra.service /etc/systemd/system/nomess.service
sudo install -D -m 0644 deploy/nomess.cron /etc/cron.d/nomess
sudo systemctl daemon-reload
sudo systemctl enable --now nomess.service
```

cron 行使用 `/var/lib/lyra/cron.lock` 和 `/var/lib/lyra/cron.log`，需保证运行用户可写该目录；NAS 生产使用库主用户 `ZGL`。cron 每天 04:17 先执行增量扫描，再执行一次预算 200、带 30 分钟 jitter 的自动刮削。服务默认只监听 loopback；如需直接绑定 LAN，可显式设置 `server.allow_non_loopback=true`，并保留鉴权与网络边界。

前端页面不编译进 Go，升级前端只需更新 `/opt/lyra/web`；Go 与页面可以各自版本管理，但 API 契约需保持兼容。

服务已部署到 NAS 生产；cron 已安装，首次定时执行待确认。真实 Navidrome/写入回滚验收尚未完成；本模板不应被当作“已完成写入验收”证明。
