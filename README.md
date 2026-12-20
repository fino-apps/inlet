# Inlet

这是一个用 Fino 生成的 Go 服务。默认示例提供 Resource 的 HTTP/gRPC CRUD，数据保存在内存中，重启后清空。

## 本地运行

需要 Go 1.26.11 或更新版本、Fino，以及 PATH 中的 `protoc-gen-go` 和 `protoc-gen-go-grpc`。首次构建需要访问 Go 模块代理解析依赖。在项目根目录执行：

```bash
fino doctor --targets=api,service
fino build --targets=api,service
cd backend
test -f .env || cp .env.example .env
go run ./cmd/inlet-server
```

默认 HTTP、gRPC、调试端口分别为 `31101`、`31102`、`31103`。在 `backend/.env` 中修改端口，后续启动沿用已有的环境文件和分页密钥。用 Ctrl-C 停止服务。

本地演示配置监听所有网卡，HTTP 和 gRPC 默认未启用认证。对外部署前配置访问控制，并为每个部署设置独立的 `PAGINATION_ENCODED_KEY`，重启时沿用该值。

服务默认加载 `backend/configs/` 中的 YAML。需要接入 Nacos 时，按 `backend/.env.example` 配置 `NACOS_SERVER_ADDR` 和对应的命名空间、分组及凭据。服务启动时优先读取远端 YAML，读取或加载失败时使用本地配置。

## 调用接口

启动后，在另一个终端创建一条资源：

```bash
curl -fsS http://localhost:31101/inlet/v1/resources \
  -H 'Content-Type: application/json' -d '{"key":"first","name":"first resource"}'
```

也可以用 VS Code 的 REST Client 打开 [requests.http](requests.http)，重启服务后从头按顺序发送。请求文件会传递创建响应中的 ID 和列表的分页 token，并验证局部更新、删除及错误响应。修改 HTTP 端口后，同步调整文件顶部的 `baseUrl`。

更多接口见 [API 文档](docs/) 和 [OpenAPI](openapi/)。这两个目录在生成后可用。

## 修改契约与重新生成

从 [proto/](proto/) 修改 RPC、消息或 HTTP 绑定，再在项目根目录执行：

```bash
fino build --targets=api,service
go -C go test ./...
go -C backend test ./...
```

需要 Go 客户端时，将 `client` 加入构建目标。可编辑 [ER 配置](.fino/er.yaml) 调整生成的 [模型 ER 图](docs/er.md)。

应用入口在 `backend/cmd/inlet-server/`，业务实现位于 `backend/internal/inlet/`。协作与维护约定见 [AGENTS.md](AGENTS.md)。

### 第一次添加业务 RPC

为资源增加一个只返回名称的查询。在 `proto/inlet/v1/inlet.proto` 的 service 内添加：

```proto
rpc GetResourceName(GetResourceRequest) returns (GetResourceNameResponse) {
  option (google.api.http) = {get: "/inlet/v1/resources/{resource_id}/name"};
}
```

在 service 外添加响应消息：

```proto
message GetResourceNameResponse {
  string name = 1;
}
```

运行 `fino build --targets=api,service`。在 `backend/internal/inlet/app/app.go` 找到生成的 `GetResourceName` 方法，保留方法签名和上方的生成标记，将方法体改为：

```go
resource, err := s.GetResource(ctx, in)
if err != nil {
    return nil, err
}
return &pb.GetResourceNameResponse{Name: resource.GetResource().GetName()}, nil
```

保存后执行：

```bash
gofmt -w backend/internal/inlet/app/app.go
fino build --targets=api,service
go -C backend test ./...
```

确认上面的方法体仍在。重启服务并重新创建资源，将响应中的 `resource.id` 赋给 shell 变量 `id`，请求 `curl -fsS "http://localhost:31101/inlet/v1/resources/$id/name"`，响应应包含该资源的名称。

## 本地运行 API Console

启动后端后，在项目根目录执行以下命令。前端需要 Node.js 和 npm，首次生成或依赖锁文件变化后执行 `npm ci`。

```bash
fino doctor --targets=frontend
fino build --targets=frontend
cd frontend
npm ci
API_PROXY_TARGET=http://127.0.0.1:31101 npm run dev
```

打开 Vite 输出的本地地址并进入 API Console。只查看前端页面时可直接运行 `npm run dev`。多服务项目在 `backend/.env` 中分别设置各服务的 `<服务名>_SERVER_HTTP_PORT`、`<服务名>_SERVER_GRPC_PORT` 和 `<服务名>_SERVER_DEBUG_PORT`。已有前端项目升级时，将当前代理配置合并进 `frontend/vite.config.ts`。

## 项目技能

默认项目指南位于 `skills/fino/`。其他内置技能放在 `skills/.optional/`，将选中的完整目录移入 `skills/` 即可按需使用。技能清单和操作示例见 [skills/README.md](skills/README.md)。

## 部署

发布配置包含前端镜像。运行 GoReleaser 前，先在项目根目录执行 `fino build --targets=frontend`。构建环境和发布步骤见 [Docker Compose](deploy/compose/README.md)。
