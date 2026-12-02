# M0 / M1 实现记录

日期：2026-12-02。阶段：已创建 fork，并实现可在本机运行的只读预览版。部署和真实 Cloudflare 链路验收由用户在 Debian 13 VPS 上操作。

## 已落地的范围

- fork `FIXUAI/h5ai`；本地 origin 指向 fork，upstream 指向 lrsjng/h5ai，开发分支 refactor/go。保留上游 Git 历史和原有源码，旧构建元数据存 legacy。
- Go 1.27.4、Node 24.19.0；x/sys v0.50.0 要求的模块最低版本为 Go 1.26。前端使用 TypeScript 7.0.2、Vite 8.4.1，浏览器测试使用 Playwright 1.65.2，均锁定准确版本。
- 只读目录列表/目录树、分页/筛选/排序、面包屑和列表/网格；前端编译后嵌入 Go 程序。
- 所有用户文件入口经过 safefs 和 Policy。Policy 收到规范化路径；Windows 按大小写不敏感策略归一化，为未来权限功能预留入口。
- Linux 使用 x/sys 提供的 openat2，一次句柄相对解析同时禁止逃逸、符号链接、magic link 和跨挂载。比原计划的通用 os.Root 更严格，目标 Debian 13 可采用此 API；不支持时启动失败。
- Windows 用相对父目录句柄的 NtCreateFile 逐段打开，每段拒绝 reparse point，遍历期间不共享删除权限以固定祖先目录。常规文件通过句柄检查硬链接计数，特殊文件拒绝提供正文。
- 流式下载、HEAD、单 Range、条件请求，默认附件下载、nosniff、CSP 和禁止共享缓存；静态哈希资源单独可缓存。文本预览 256 KiB 上限；原生图片/音视频按白名单 MIME 提供，HTML/SVG/PDF 不嵌入。
- 有界连接/活动请求/下载、请求头与空闲超时、滚动写超时、目录扫描与分页上限。
- stdout JSON 访问日志，记录 UTC、request ID、状态、字节、耗时、peer/client IP；不记查询串、Cookie、Authorization 和正文。日志持久化/轮换由容器或 journal 处理。
- 本地样例生成器、Go 单元/HTTP 集成/模糊测试、浏览器检查与 Debian 13 / Windows CI 配置。

## 对原计划的合理调整

**SQLite 推迟到 M2。** 首版没有会话/管理任务/策略数据需要持久化。现在引入驱动只增加依赖和资源消耗，不能产生有效业务验收；到 M2 与管理员会话一同选择并锁定驱动，测量资源、迁移与备份。因此 M0 完成的是只读版本需要的工具链与文件访问验证，不宣称 SQLite 或无覆盖写操作的原型已完成。

**Linux 直接采用 openat2。** 用户明确只用 Debian 13，无需为老 Linux 实现复杂降级路径。容器 seccomp/实际内核仍需要验收。Windows 适配为本机开发与测试使用，不等同于已测试 Debian 行为。

**日志先输出给宿主管理。** 当前日志已有真实 IP 信任边界，但还没有访问统计 UI、IP 保留期调度或 SQLite 聚合。日志轮换由部署示例约束，M4 再实现管理后台和统计口径。

**测试不依赖生产 VPS。** 生成测试文件、本机浏览器、HTTP 集成和 Debian 13 CI 先行；旧站不做主动测试，不自动备份，不在用户 VPS 执行命令。

## 尚未交付

管理员登录/CSRF/会话、上传/重命名/回收站、原子无覆盖写入、URL 导入及最终文件名识别、SSRF 网络客户端、目录密码/撤销、统计后台和公共下载 CDN 缓存策略均属于 M2–M4，界面不会显示可误用的未完成管理入口。

本轮没有测试 Docker 镜像构建、真实 OpenResty/Cloudflare 链路、Debian VPS 内核/文件权限、Linux arm64 原生运行、生产备份恢复或512 MiB资源目标。测试报告只记录实际完成结果。
