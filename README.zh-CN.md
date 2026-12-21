# Inlet

[English](README.md) | 简体中文

面向群晖 DSM 的紧凑双栏文件管理与后台传输工具。在同一工作区中同时浏览本地 NAS 共享目录与 WebDAV 云盘，支持分方向并行传输和手动单向同步。所有 DSM 管理员共用一个工作区。

![Inlet 演示](docs/assets/demo.gif)

## 核心功能

- **双栏文件管理** — 左侧为 WebDAV 云盘，右侧为 NAS 共享目录。支持跨栏拖拽、多选（`Shift` / `Ctrl` / `⌘`）、重命名（`F2`）、删除确认（`Delete`）、目录筛选、排序与属性查看。
- **分方向并行传输** — 下载（云盘 → NAS）与上传（NAS → 云盘）使用独立配额，默认最多 **3 个并行下载**与 **3 个并行上传**，避免大文件下载阻塞上传；写入相同或重叠目标路径的任务自动串行互斥，防止覆盖冲突。
- **持久化队列与独立进度** — 活动任务独立展示阶段（扫描、校验、传输）和当前文件进度。关闭 DSM 窗口不影响已入队任务；重启后自动恢复等待中的记录，并将中断任务标记为「服务中断」供核对后重试。已结束记录超过 30 天自动清理。
- **手动单向同步** — 配置方向和源/目标目录后按需触发「立即同步」。仅复制新增内容，不传播删除；同名同大小文件通过强 ETag 摘要缓存或内容校验判断是否跳过，存在差异时保留目标并报告冲突。
- **安全 WebDAV 与原子写入** — 上传先写入同目录临时文件 `.inlet-part-*`，再通过禁止覆盖的 `MOVE`（`Overwrite: F`）发布；下载和 NAS 重命名采用原子无覆盖重命名。
- **浅色 / 深色主题** — 顶栏一键切换主题，适应不同使用环境。

## 界面预览

| 深色模式 | 浅色模式 |
| :---: | :---: |
| ![深色模式主界面](docs/assets/overview-dark.png) | ![浅色模式主界面](docs/assets/overview-light.png) |

| 并行传输活动 | 同步任务 |
| :---: | :---: |
| ![并行传输活动面板](docs/assets/transfers.png) | ![同步任务面板](docs/assets/tasks.png) |

## DSM 安装与使用

**环境要求：** x86_64 架构、DSM `7.2-72806` 或更高版本。

1. 在「套件中心 → 手动安装」中选择 Release 下载的（或本地 `.fino/release/` 生成的）`inlet-<version>-dsm7-x86_64.spk`。以管理员身份通过 HTTPS 登录，从主菜单打开 **Inlet**。
2. 在「控制面板 → 共享文件夹 → 编辑 → 权限」中切换至「系统内部用户」，为 `inlet` 授予所需目录的读写权限（仅作上传来源时可只读）。返回 Inlet 重新检测并添加目录。
3. 添加 WebDAV 连接，填写名称、完整地址（如 `https://cloud.example.com/dav/`）、用户名与密码。编辑名称时密码留空沿用原值；修改地址或用户名须重新输入密码。
4. 选中文件或目录拖至对侧，或点击选中栏中的「复制到云盘 / 复制到 NAS」。快捷键：`Enter` / 双击进入目录，`F2` 重命名，`Delete` 确认删除，`Esc` 取消选择。
5. 在「同步任务」面板创建单向任务，需要时点击「立即同步」。

## 运维与排查

- **访问校验** — 通过 DSM nginx 的 `/inlet/` 入口代理至本机 `127.0.0.1:8082`。每次 API 请求均校验 DSM 会话与 `administrators` 组，写请求另校验同源。
- **数据备份** — 停止套件后备份 `/var/packages/inlet/var/`，重点保留 `inlet.db`（SQLite WAL）及包含 AES-GCM 加密密钥的 `inlet.env`。请勿将密钥写入日志或提交至仓库。
- **日志排查** — 安装问题查看 `/var/log/synopkg.log`；运行日志执行 `sudo journalctl _SYSTEMD_USER_UNIT=pkguser-inlet.service -n 100`。
- **WebDAV 兼容性** — 使用 Basic 认证。若遇到重定向，请检查路径及 AList / OpenList 存储的「本地代理」设置。传输连续两分钟无进展会自动中止；如进程被强制终止，可在确认无任务运行后检查 `.inlet-part-*` 临时残留。
- **系统目录排除** — 浏览和递归同步会自动忽略 `@eaDir`、`#recycle`、`#snapshot` 及传输临时文件。

## 开发与构建

**依赖：** Go `1.27.5+`、Fino、`protoc-gen-go`、`protoc-gen-go-grpc`、Node.js `20.19+`（或 `22.12+`）、`npm`、OpenSSL 和 `tar`（构建 SPK 另需 `zig`）。

```sh
fino doctor --output=. --targets=api,service,frontend
fino build --output=. --targets=api,service,frontend
(cd go && go test ./...)
(cd backend && go test ./...)
(cd frontend && npm ci && npm run build)
bash deploy/synology/build.sh
```

关键目录与契约：[proto](proto/inlet/v1/inlet.proto)、[API 文档](docs/)、[OpenAPI](openapi/inlet/v1/inlet.yaml)、[工作区服务](backend/internal/inlet/domain/service/)、[WebDAV 适配器](backend/internal/inlet/infra/webdav/)、[凭据加密](backend/internal/inlet/infra/vault/) 和 [requests.http](requests.http)。

### 本地开发预览

本地模式不包含 DSM 鉴权，仅供可信开发机使用。

```sh
cd backend
if [ ! -f .env ]; then
  (umask 077; printf 'INLET_WEBDAV_CREDENTIAL_KEY=%s\n' "$(openssl rand -base64 32)" > .env)
fi
go run ./cmd/inlet-server
```

另开终端启动前端开发服务器（代理 API 请求至 `127.0.0.1:31131`）：

```sh
cd frontend && npm run dev
```

## 开源协议

本项目采用 [Apache License 2.0](LICENSE) 协议开源。
