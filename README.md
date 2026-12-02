# h5ai Go rewrite

保留 h5ai 文件目录浏览风格的轻量重构。fork 自 [lrsjng/h5ai](https://github.com/lrsjng/h5ai)，保留上游历史和 MIT 许可。当前开发分支为 `refactor/go`。

当前实现是 **M1 只读预览版**：目录树、面包屑、排序、筛选、分页、列表/网格、文件下载/续传、有限预览及 JSON 访问日志。没有管理员写接口、URL 导入和目录密码；这些按计划在后续阶段实现。仅配置公开文件目录，不要把操作系统根目录、源码或配置目录设为公开根目录。

## 本机体验

需要 Go 1.27.4、Node 24.19.0 或兼容版本。构建不需要 Python，也不需要 PHP 或运行中的 Node 服务。

```powershell
npm ci --ignore-scripts
npm run build
node scripts/generate-fixtures.mjs --entries=220
go run ./cmd/h5ai --root .testdata/files
```

然后打开 `http://127.0.0.1:25025`。默认只监听回环地址。Linux 使用相同命令；发布程序无需 Node。Go 文件访问适配目前支持 Linux 和 Windows。

生成器创建 TXT、Markdown、CSV、JSON、HTML、SVG、PNG、GIF、BMP、PDF、ZIP、WAV、BIN 等样例及中文、空格、符号、空文件、隐藏文件和多层目录，清单在 `.testdata/manifest.json`。默认大文件 16 MiB；可用 `--large-mib=128` 和 `--entries=10000` 扩大测试。不会覆盖已存在的测试文件。测试目录、清单、缓存和程序产物均不提交 Git。

## 构建和测试

```powershell
npm run build
go test ./...
go vet ./...
go test -fuzz=FuzzRelative -fuzztime=10s -parallel=2 ./internal/safefs
go build -buildvcs=false -trimpath -ldflags="-s -w -X main.version=0.1.0-m1" -o artifacts/h5ai-windows-amd64.exe ./cmd/h5ai
node scripts/browser-smoke.mjs
```

本机浏览器检查默认使用已安装的 Chrome，可设置 `H5AI_BROWSER` 为浏览器可执行文件路径。脚本会启动本机服务、完成检查后停止服务。Linux 可使用 Playwright 安装的 Chromium；Debian 13 CI 执行原生文件访问、竞态测试和 amd64/arm64 交叉构建。Windows 创建符号链接可能需要系统权限，跳过项必须在报告中保留。

下载默认 `attachment`、`nosniff` 和禁止共享缓存。HTML/SVG/PDF 不做同源内嵌预览，Markdown 仅展示纯文本。默认隐藏并拒绝点文件、旧 `_h5ai` 目录、符号/硬链接和保留路由。为统一跨平台边界，冒号、反斜线、设备名、末尾空格/点，以及含 `%` 后接两个十六进制字符的名称均拒绝；迁移时需重命名这类少见名称，普通 `100%.txt` 可用。

Linux 采用 `openat2` 且禁止链接/跨挂载访问；目标是 Debian 13。若容器 seccomp 或内核不支持需要的解析标志，程序启动失败并提示，不会降级到普通拼路径打开。

## Debian 13 和 1Panel

部署由你在 VPS 操作，见 [部署说明](docs/DEPLOY_DEBIAN13.md)。应用端口为 **25025**，浏览器通过 OpenResty 443/HTTPS 访问。提供 [Compose](deploy/compose.yaml)、[systemd](deploy/h5ai.service) 和 [反代 location](deploy/openresty-location.conf) 示例，均需替换实际域名、目录及网络。

1Panel 的真实 IP 功能建议选择 `CF-Connecting-IP`，只信任 Cloudflare 官方网段；OpenResty 再用 `X-Real-IP: $remote_addr` 转发给应用。应用只信任直接连接它的 OpenResty 地址。详见部署说明，不填 `0.0.0.0/0` 或 `::/0`。

## 设计与记录

- [开发计划](docs/DEVELOPMENT_PLAN.md)
- [M0/M1 实现说明与阶段边界](docs/IMPLEMENTATION_M1.md)
- [测试报告](docs/TEST_REPORT_M1.md)
- [安全测试矩阵](docs/SECURITY_TEST_PLAN.md)
- [初始研究快照](docs/RESEARCH.md)及[一手来源](docs/SOURCES.md)

旧站继续服务。旧站备份、生产迁移和 VPS 操作由用户负责；本仓库不会自动修改旧站。后续 URL 导入完成并通过安全验收后，可以用旧站的公开文件 URL 逐项导入新站。
