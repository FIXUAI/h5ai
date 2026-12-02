# Debian 13 / 1Panel 部署说明

状态：M1 只读预览版。由用户在自己的 VPS 操作；本项目不会自动连接服务器、改 DNS、备份旧站或替换旧站。以下示例需要按实际域名和网络修改，Docker/真实 CDN 链路仍需用户环境验收。

## 1. 数据目录与运行方式

公开文件目录示例 `/srv/h5ai/files`；程序、配置、日志、未来数据库必须在外部。默认不提供符号链接、多硬链接、点文件及文件系统边界外内容。若目录里已有链接/挂载，迁移前检查，不能把“列表没显示”当成迁移成功。

本阶段所有数据只读挂载，目录和文件需要运行 UID 的读取/遍历权限。容器用户为 `65532:65532`；systemd 使用 DynamicUser，只读公开内容可按实际数据策略设置目录/文件权限，不为方便上传而授予全局写权限。

两种方式任选其一：

- **1Panel OpenResty 与应用均在容器**：应用加入 OpenResty 所在 Docker 网络，监听 `0.0.0.0:25025`，上游写 `h5ai:25025`，默认不发布宿主机端口。容器内的 127.0.0.1 仅指该容器自身。
- **主机运行应用**：监听 `127.0.0.1:25025`，只有主机上的反代可直接使用它。若 OpenResty 在容器，需另行设计可达的桥接地址并限制访问；不要直接改成公网监听来凑通网络。

外部浏览器走 HTTPS 443，Cloudflare 无需直接代理 25025。

## 2. 1Panel 真实 IP：两层信任

用户提供的 1Panel“真实 IP”功能可以完成边缘 IP 还原。当前链路为 Cloudflare → OpenResty → h5ai，建议：

1. 在该站点启用真实 IP，IP Header 选择 **CF-Connecting-IP**。
2. 可信 IP 来源填写 **Cloudflare 官方 IPv4/IPv6 网段**。不要填写 `0.0.0.0/0`、`::/0`，也不要把普通访客网段设为可信来源。
3. OpenResty 恢复 `$remote_addr` 后，通过 `proxy_set_header X-Real-IP $remote_addr;` 传给应用，覆盖客户端原先提供的 X-Real-IP。示例同时清除不使用的 CF-Connecting-IP/X-Forwarded-For，避免混淆。
4. 应用配置 `--ip-header=X-Real-IP`，`--trusted-proxies` 填**直接连接应用的 OpenResty 地址**，优先固定容器 IP 的 `/32` 或 `/128`。不要再次在应用这里填 Cloudflare 网段，因为应用对端通常是 OpenResty。
5. 若存在 FRP 或额外中转，按实际相邻代理逐层分析，不直接沿用本示例。若整个 Docker 子网被信任，该网段其他容器也可能伪造来源，优先缩小范围。

2026-12-02 从 Cloudflare 官方地址核对的网段，见 [cloudflare-realip.conf](../deploy/cloudflare-realip.conf)。该文件是参考快照；上线前重新核对，后续更新网段。使用面板功能时避免再重复引入同样的手工 real_ip 配置。

官方地址：[IPv4](https://www.cloudflare.com/ips-v4)、[IPv6](https://www.cloudflare.com/ips-v6)、[头部说明](https://developers.cloudflare.com/fundamentals/reference/http-headers/)。

验证时分别检查 OpenResty 日志和应用 JSON 日志。应用同时保留 peer_ip 和 client_ip；从非可信来源伪造 X-Real-IP 应被忽略。若 Cloudflare 开启 Pseudo IPv4 的覆盖模式，还需要核对 IPv6 访客的记录方式。

## 3. Compose / 1Panel 编排

参考 [compose.yaml](../deploy/compose.yaml) 和 [environment.example](../deploy/environment.example)。示例不预设你实际的 1Panel 网络名和容器 IP；需要先在面板中确认并替换。

源码目录包含 Dockerfile。在部署前自行构建/载入镜像，或者从 CI 下载单程序采用 systemd。当前没有发布经过 Docker 构建验证的镜像，不要把示例镜像名当作现成远程镜像。

本地构建示例（在克隆的仓库根目录执行）：

```sh
docker build --build-arg VERSION=0.1.0-m1 -t h5ai-go:0.1.0-m1 .
```

若使用面板编排，请删除或调整示例 `build` 部分，引用你已构建的镜像，并通过面板提供 PUBLIC_ORIGIN、FILES_DIR、TRUSTED_PROXIES、OPENRESTY_NETWORK。CLI 场景可将 environment.example 复制为你私有的环境文件，再用 `docker compose --env-file ... -f deploy/compose.yaml up -d`。

默认只读文件挂载、非 root、只读镜像、无 capabilities、资源及日志上限。不挂 Docker socket；此版无需数据库卷和暂存写目录。

## 4. systemd

将对应架构程序放入 `/usr/local/bin/h5ai`，验证 SHA256；参考 [h5ai.service](../deploy/h5ai.service)，修改公开域名和文件目录后由你安装服务。该配置适用于主机代理可访问回环地址的模式。

应用日志输出 JSON 到 stdout，systemd 收到 journal；容器由 json-file 轮换。不要把日志落在公开文件目录。若需要严格按天清理，可在 Debian 的 journald 配置中设置保留上限，本版未在进程内实现日志文件管理和仪表盘。

## 5. OpenResty 与 Cloudflare

反代 location 参考 [openresty-location.conf](../deploy/openresty-location.conf)，加入该域名的站点配置；保留由你管理的证书、HTTPS 跳转及 real_ip 设置。域名必须与应用 `--origin` 一致。不要增加直读数据目录的 root/alias/autoindex location，也不需要 PHP。

Cloudflare 使用 Full (strict)。本阶段只有带哈希的 `/assets/` 文件可缓存，其他响应 `private, no-store`。在 Cloudflare 配置目录、文件、API 的缓存绕过规则，不给整个域名设置强制“缓存所有内容”。OpenResty 示例关闭 proxy_cache 和代理缓冲。

后续目录密码功能上线前，需要再次验证缓存隔离；当前只读公开版没有密码目录，不能依靠“以后加个界面锁”保护现有直链。回源访问日志也看不到所有 CDN 命中请求。

## 6. 上线验收与旧站导入

先用新域名/受限测试入口运行，核对首页、手机、中文/符号文件名、HEAD/Range、大文件、真实 IP、日志轮换、链接/隐藏文件拒绝和程序重启。Linux 实际内核/容器需支持受限 openat2，启动报错时先检查内核及 seccomp，不能关闭路径约束来绕过。

旧站继续服务，由用户备份。URL 导入是 M3 的后续功能，现在不能从新界面发起远程下载。届时可把旧站的公开文件直链作为来源；不会把旧站目录页面自动当作可递归迁移的文件清单。当前可自行复制文件，再对照清单与哈希验证。

目前无需提供测试 VPS 或密码。以后若需要代理链或 Linux 运行问题协作，可以先在 VPS 上运行仓库提供的测试命令，将去敏后的日志/结果带回本聊天；这不依赖共享 SSH 凭据。
