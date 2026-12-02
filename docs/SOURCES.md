# 一手来源与证据索引

核查日期：2026-12-02（Asia/Shanghai）。以下结论来自实际读取的上游源码、GitHub API 或官方页面；不采用转载文章替代版本范围。未来发布前重新核对可能变化的套餐、代理网段、依赖与工具链。

本地研究快照放在 `.research/evidence`，上游浅克隆放在 `.research/upstream`；它们用于本机复核，计划不提交到 fork。本文提供可独立重查的公开来源。源码基线为 `aa94de4945e69ff742525cd4d648c91e5c9d8cd2`。

## S01

**上游仓库、提交与发布元数据**

- [仓库](https://github.com/lrsjng/h5ai)
- [固定源码提交](https://github.com/lrsjng/h5ai/commit/aa94de4945e69ff742525cd4d648c91e5c9d8cd2)
- [v0.30.0 Release](https://github.com/lrsjng/h5ai/releases/tag/v0.30.0)
- [默认分支最新提交 API](https://api.github.com/repos/lrsjng/h5ai/commits?per_page=1)
- [Release API](https://api.github.com/repos/lrsjng/h5ai/releases/tags/v0.30.0)

核查方式：GitHub CLI 的只读 API。默认分支提交时间为 2021-01-24；Release `published_at` 为 2024-11-09T22:40:32Z（北京时间 2024-11-10 06:40:32）。本地证据：`github-repository.json`、`github-head.json`、`github-release-v0.30.0.json`。不能用仓库 updated_at/pushed_at 代替默认分支的代码更新日期。

## S02

**许可证与图标署名**

[固定版本 README](https://github.com/lrsjng/h5ai/blob/aa94de4945e69ff742525cd4d648c91e5c9d8cd2/README.md)

README 明确 MIT License，并注明部分 Material Design 图标为 CC BY 4.0。fork 与派生分发需保留相应许可和署名。

## S03

**源码结构、依赖与调用路径**

- [package.json](https://github.com/lrsjng/h5ai/blob/aa94de4945e69ff742525cd4d648c91e5c9d8cd2/package.json)
- [构建脚本](https://github.com/lrsjng/h5ai/blob/aa94de4945e69ff742525cd4d648c91e5c9d8cd2/ghu.js)
- [Markdown 与 HTML 自定义内容](https://github.com/lrsjng/h5ai/blob/aa94de4945e69ff742525cd4d648c91e5c9d8cd2/src/_h5ai/public/js/lib/ext/custom.js)
- [上下文与信息页口令](https://github.com/lrsjng/h5ai/blob/aa94de4945e69ff742525cd4d648c91e5c9d8cd2/src/_h5ai/private/php/core/class-context.php)
- [默认选项](https://github.com/lrsjng/h5ai/blob/aa94de4945e69ff742525cd4d648c91e5c9d8cd2/src/_h5ai/private/conf/options.json)
- [打包](https://github.com/lrsjng/h5ai/blob/aa94de4945e69ff742525cd4d648c91e5c9d8cd2/src/_h5ai/private/php/ext/class-archive.php)
- [缩略图](https://github.com/lrsjng/h5ai/blob/aa94de4945e69ff742525cd4d648c91e5c9d8cd2/src/_h5ai/private/php/ext/class-thumb.php)

通过本地浅克隆逐项核对。shell 调用和 HTML 插入属于需分析的调用面，不能单凭关键词认定命令注入或 XSS 已可利用。

## S04

**Go 官方：抵抗路径遍历的文件 API**

[Traversal-resistant file APIs](https://go.dev/blog/osroot)

本次读取 HTTP 200。支持关于 Go 1.24 引入 os.Root、链接/TOCTOU 风险和 bind mount 边界的判断。本地证据：`go-osroot.body`、`go-osroot.txt`。

## S05

**Go 官方 os.Root API**

[os.Root](https://pkg.go.dev/os#Root)

本次读取 HTTP 200。文档说明 Root 把文件访问限制在目录树内，但会跟随符合规则的根内符号链接；部分写操作标明 Go 1.25 添加。仅使用 Root 不等于禁止所有链接。本地证据：`go-os-root-reference.body`。

## S06

**OWASP 文件上传**

[File Upload Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/File_Upload_Cheat_Sheet.html)

本次读取 HTTP 200。用于存储隔离、文件名限制、资源限制、权限、内容处理与下载边界设计。本项目允许管理员保存多种扩展名，因此以数据存储/禁止执行/限制预览为基础，不能仅靠扩展名黑名单。

## S07

**OWASP 会话管理**

[Session Management Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/Session_Management_Cheat_Sheet.html)

本次读取 HTTP 200。用于会话随机性、轮换/撤销、Cookie 标志和作用域设计。

## S08

**OWASP 口令存储**

[Password Storage Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/Password_Storage_Cheat_Sheet.html)

本次读取 HTTP 200。当前文档推荐 Argon2id，最低配置基线为内存 19 MiB、迭代 2、并行度 1；最终参数仍需测量服务器能力并限制并发验证，不能用快速 SHA-512 替代口令散列。

## S09

**OWASP CSRF 防护**

[Cross-Site Request Forgery Prevention Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/Cross-Site_Request_Forgery_Prevention_Cheat_Sheet.html)

本次读取 HTTP 200。用于管理写接口的 token、Origin 与 Cookie 联合防护。

## S10

**OWASP SSRF 防护**

[Server Side Request Forgery Prevention Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/Server_Side_Request_Forgery_Prevention_Cheat_Sheet.html)

本次读取 HTTP 200。用于 URL 导入的目的地址校验、IPv4/IPv6、私有/本地地址、重定向与 DNS 绕过分析。项目需要最终跳转文件名，故选择显式逐跳校验，而不是放任客户端自动重定向。具体安全拨号、限制自请求和任务配额为本项目的设计要求，并非声称 OWASP 提供了现成实现。

## S11

**Cloudflare 访客头**

[Cloudflare HTTP headers](https://developers.cloudflare.com/fundamentals/reference/http-headers/)

旧 `http-request-headers` 地址本次重定向到上述页面，最终 HTTP 200。支持 CF-Connecting-IP、CF-Connecting-IPv6、X-Forwarded-For、Pseudo IPv4 等头部含义；可信来源控制必须由部署和应用共同落实。

## S12

**Cloudflare 默认缓存、上传及缓存文件限制**

[Default cache behavior](https://developers.cloudflare.com/cache/concepts/default-cache-behavior/)

本次读取 HTTP 200。文档列出缓存规则与响应头关系、按扩展名的默认行为、上传限额及可缓存文件大小：Free/Pro 单请求 100 MB、Business 200 MB；Free/Pro/Business 单个可缓存文件 512 MB。Enterprise 及自定义限额可能不同。部署时再核对实际套餐/控制台，不能从这些默认值推导当前账号的全部能力。

本地证据：`cloudflare-cache.body`、`cloudflare-cache.txt`。曾尝试 `cache/platform/limits/`（HTTP 404）及独立 maximum-upload-size 页面（HTTP 200 但没有可用正文）；数值结论来自本项实际有正文的页面。

## S13

**Cloudflare Cache-Control 语义**

[Origin Cache Control](https://developers.cloudflare.com/cache/concepts/cache-control/)

本次读取 HTTP 200。用于分析 private/no-store、Cookie 与自定义缓存配置的相互作用；不能只检查首页头部或只加 Vary 就认定密码目录不会泄漏。

## S14

**OWASP 日志**

[Logging Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/Logging_Cheat_Sheet.html)

本次读取 HTTP 200。用于结构化编码、事件字段、去敏、访问控制和保留/轮换策略。

## S15

**1Panel 官方容器编排文档**

[官方文档仓库中的 v2 编排页面](https://github.com/1Panel-dev/docs/blob/zh-CN/deploy/v2/user_manual/containers/compose/index.html)

官网旧路径本次返回 404，改从 `1Panel-dev/docs` 官方仓库读取；源文件 blob SHA 为 `39ec282ecd08e540ebe783dc770bb7741d321d53`。页面包含编排的创建、编辑、详情及 compose 文件管理。用于确认可通过面板管理编排，不据此预设用户已经安装 v2 或某种固定网络方式。

本地证据：`onepanel-compose-official.body`、`onepanel-compose-official.json`。

## S16

**Cloudflare 支持的代理端口**

[Network ports](https://developers.cloudflare.com/fundamentals/reference/network-ports/)

本次读取 HTTP 200。普通 HTTPS 代理支持列表包含 443，不包含 25025。本文采用外部 443、内部 25025 的反代设计，不需要修改 Cloudflare 去直连应用公开端口。

## S17

**Go 官方 HTTP 文件流式响应**

[net/http ServeContent](https://pkg.go.dev/net/http#ServeContent)

本次读取 HTTP 200。标准库可处理范围/条件文件响应；权限、可接受的 Range 成本、文件路径隔离及长下载超时仍需应用控制。本地证据：`go-http-reference.body`。

## S18

**NVD：h5ai 历史漏洞与关键词误命中**

- [CVE-2015-3203](https://nvd.nist.gov/vuln/detail/CVE-2015-3203)
- [NVD 查询 API](https://services.nvd.nist.gov/rest/json/cves/2.0?keywordSearch=h5ai&resultsPerPage=50)

实际读取 API HTTP 200，本地证据 `nvd-h5ai.body`。h5ai 记录的描述范围为 `<0.25.0`，CPE 上限为 0.24.1。另两条 CVE-2024-32607、CVE-2024-32611 实际属于 HDF5，已排除。NVD 引用的作者历史说明链接本次失效；没有读取或运行利用代码。

## S19

**GitHub Reviewed Advisories：marked**

- [GHSA-4r62-v4vq-hr96 / CVE-2021-21306](https://github.com/advisories/GHSA-4r62-v4vq-hr96)
- [GHSA-rrrm-qjm4-v8hf / CVE-2022-21680](https://github.com/advisories/GHSA-rrrm-qjm4-v8hf)
- [GHSA-5v2h-r2cx-5xgj / CVE-2022-21681](https://github.com/advisories/GHSA-5v2h-r2cx-5xgj)

GitHub 官方 API 已分别读取并保存。支持上游 `marked 1.2.7` 落入公告受影响范围的判断；公告说明需要处理不可信 Markdown 等前提。不能由此推导当前旧站的具体可利用性、影响进程或全部依赖版本。

## S20

**用户旧站的公开响应**

[用户现有站点](https://p.lww.icu/)

仅 GET 首页和它直接引用的两份 CSS/JS；三者 HTTP 200。首页 title 与静态资源头注释均声明 0.29.2。会话 Cookie 的值已经去敏，记录保留 Cookie 名称与属性、缓存/HSTS/Cloudflare 响应头。

本地证据：`old-site.body`、`old-site.json`、`old-site-script.body`、`old-site-style.body` 以及对应元数据。不能用一次首页响应判断全站缓存、管理入口或源站软件版本。
