# Inlet

在 DSM 窗口中管理 NAS 共享目录和 WebDAV 云盘。支持双栏浏览、后台传输和手动单向同步。所有 DSM 管理员共用一个工作区。

## DSM 安装与使用

1. 在 x86_64、DSM 7.2-72806 或更高版本的 NAS 上，打开「套件中心 → 手动安装」，选择 `.fino/release/inlet-2.0.0-3-dsm7-x86_64.spk`。以管理员身份通过 HTTPS 登录，从主菜单打开 Inlet。
2. 在「控制面板 → 共享文件夹 → 编辑 → 权限」中选择「系统内部用户」，为 `inlet` 授予所需共享文件夹的读写权限。返回 Inlet 重新检测，选择目录并添加。目录标注可读写、只读或无权访问。只读目录可作为上传来源，不能作为下载目标。
3. 输入连接名称、完整 WebDAV 地址（例如 `https://cloud.example.com/dav/`）、用户名和密码，验证并保存。优先使用 HTTPS。设置中可管理多个目录和连接。编辑时密码留空沿用原密码，修改地址或用户名须重新输入密码。若有任务引用该连接，先改绑任务；更换账号或地址后，旧传输不会重试到新账号。
4. 单击、勾选、Shift 范围选择或 Ctrl / ⌘ 多选。双击或 Enter 进入目录。拖到对侧空白处或子文件夹，或使用选中后的「复制到云盘」「复制到 NAS」按钮。右键或点击行末菜单可查看属性、复制相对路径。F2 重命名，Delete 打开删除确认，Esc 取消选择。窄屏切换面板会保留选择，复制时可直接选择目标目录并确认。
5. 在「同步任务」中选择方向和两个目录，保存后点击「立即同步」。任务只复制新增内容，不传播删除。检查同名同大小文件时会校验内容。目录查询和下载返回相同的强 ETag 时，按连接、路径、ETag、大小和修改时间缓存远端摘要。没有可确认的强 ETag 或标识改变时，需重新读取远端内容。内容相同则跳过，其他同名项保留目标并报告冲突。手动传输默认不覆盖同名项。

多选文件通过一次请求整批入队，任一项校验失败会回滚本批入队。「传输」面板分别显示扫描目录、校验 NAS、校验云盘和传输文件，进度条表示当前文件的进度。每次运行最多展示 100 条异常详情。关闭 DSM 窗口不影响已入队的工作。重启后继续等待中的记录，执行中的记录标为中断，可检查目标后重试。重试创建关联原记录的新记录，从文件开头开始，已写入的文件不会回滚。历史记录每页 50 条，可单条清理或批量清理所有已结束记录，清理会同时移除对应的同步历史和重试入口。启动和传输结束时自动清理超过 30 天的记录。

## 运维与排查

- 套件通过 DSM nginx 的 `/inlet/` 入口访问本机 `127.0.0.1:8082`。每次 API 请求校验 DSM 会话和 administrators 组，写请求另校验同源。401 / 403 时请重新通过 HTTPS 登录并从主菜单打开。
- 套件中心可启动、停止和升级。服务停止后将 `/var/packages/inlet/var/` 整体备份，尤其是 `inlet.db`（SQLite WAL 文件）和包含加密密钥的 `inlet.env`。升级仅补齐缺失的配置和密钥。不要把密钥放进日志或仓库。本次重构不迁移旧版数据。
- 安装问题检查 `/var/log/synopkg.log`，运行问题检查 `sudo journalctl _SYSTEMD_USER_UNIT=pkguser-inlet.service -n 100`。窗口无法加载时检查端口占用、nginx 和浏览器中的 HTTPS 访问地址。
- WebDAV 使用 Basic 认证。遇到重定向时检查路径和 AList / OpenList 存储的「本地代理」设置。上传先写同目录临时文件，再使用禁止覆盖的 WebDAV `MOVE` 发布。服务端需支持 MOVE 并遵守 `Overwrite: F`。下载及 NAS 重命名使用系统的原子无覆盖重命名，文件系统不支持时会报错。传输连续两分钟无进展会中止，上传发布失败后尝试清理临时文件。若进程被强制终止或清理失败，请在确认无任务运行后通过 File Station 或云盘管理端检查 `.inlet-part-*` 残留。
- NAS 浏览和递归同步会排除 `@eaDir`、`#recycle`、`#snapshot` 等系统目录和传输临时文件。大目录使用虚拟滚动，排序与过滤仍基于当前目录的完整列表。

## 开发和构建

需要 Go 1.26.11+、Fino、protoc-gen-go、protoc-gen-go-grpc、Node.js 20.19+ 或 22.12+、npm、OpenSSL 和 tar。构建 SPK 还需要 Zig，以静态链接 SQLite 依赖。项目根目录执行以下命令。

```sh
fino doctor --output=. --targets=api,service,frontend
fino build --output=. --targets=api,service,frontend
(cd go && go test ./...)
(cd backend && go test ./...)
(cd frontend && npm ci && npm run build)
bash deploy/synology/build.sh
```

生成契约见 [proto](proto/inlet/v1/inlet.proto)、[API 文档](docs/) 和 [OpenAPI](openapi/inlet/v1/inlet.yaml)。[RPC 实现](backend/internal/inlet/app/app.go) 适配请求，[工作区](backend/internal/inlet/domain/service/) 基于 Fino 生成的 SQLite 仓储管理数据源和传输队列，[WebDAV 适配器](backend/internal/inlet/infra/webdav/) 处理网络访问，[凭据加密](backend/internal/inlet/infra/vault/) 处理 AES-GCM 加解密。套件只装配 Fino HTTP 入口。前端使用生成的路由和客户端，构建时从 OpenAPI 派生类型，从 [品牌 SVG](frontend/brand/inlet.svg) 生成 Web 和套件图标。生成的开发工具页不参与产品构建。

本地验证使用隔离目录。本地模式无 DSM 校验，仅供可信开发机使用，不要开放到网络。

```sh
cd backend
if [ ! -f .env ]; then
  (umask 077; printf 'INLET_WEBDAV_CREDENTIAL_KEY=%s\n' "$(openssl rand -base64 32)" > .env)
fi
go run ./cmd/inlet-server
```

已有 `.env` 时请确认其中持久保存了 `INLET_WEBDAV_CREDENTIAL_KEY`，值为 32 字节随机数的 Base64 编码，并按 `backend/.env` 中的 `INLET_SERVER_HTTP_PORT`（默认参考 `backend/.env.example`）启动 HTTP/gRPC/Debug 端口。另开终端在 `frontend/` 运行 `npm run dev`。Vite 将 API 请求代理到本机 31131 端口。示例见 [requests.http](requests.http)。
