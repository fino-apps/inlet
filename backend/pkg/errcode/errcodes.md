# 业务错误码

> 此文件由 `errorxgen` 自动生成，请勿手动修改。

本文档是业务错误码的统一索引。模块顺序为：`platform` 优先，其它模块按定义文件名升序排列；同一模块内按错误子码升序排列。

## 编码与字段约定

- `错误码`：稳定的机器可读业务标识，格式为 `appCode(1位) + bizCode(4位) + code(4位)`；客户端和服务间应按错误码判断，不要按消息文本判断。
- `Reason / 名称`：稳定的业务原因名称，用于代码调用、日志检索和错误判断；名称一旦发布不应复用。
- `消息模板`：面向调用方或用户的可读消息，可包含 `{key}` 占位符；不承载底层异常和敏感信息。
- `场景说明`：说明错误何时发生，帮助调用方和维护者正确处理。
- `HTTP 状态`：协议层映射，不参与业务错误码唯一性；未配置时使用 `500`。
- `SLA 统计`：仅用于稳定性指标和告警策略；未配置时使用 `是`。运行时的 `extra/metadata` 属于单次错误上下文，不在错误码目录中固定。

## 总览

| 业务模块 | 定义文件 | appCode | bizCode | 错误数 | 错误码范围 |
| --- | --- | ---: | ---: | ---: | --- |
| platform | platform.yaml | 1 | 6 | 10 | 100060400 - 100060504 |
| inlet | inlet.yaml | 1 | 6 | 12 | 100060601 - 100061052 |

## platform

| 错误码 | Reason / 名称 | 消息模板 | 场景说明 | HTTP 状态 | SLA 统计 |
| ---: | --- | --- | --- | ---: | --- |
| 100060400 | PlatformBadRequest | bad request | request cannot be processed | 400 | 否 |
| 100060401 | PlatformUnauthenticated | authentication required | request has no valid authentication | 401 | 否 |
| 100060403 | PlatformForbidden | permission denied | authenticated caller lacks permission | 403 | 否 |
| 100060404 | PlatformNotFound | resource not found | requested platform resource does not exist | 404 | 否 |
| 100060409 | PlatformConflict | resource conflict | request conflicts with current resource state | 409 | 否 |
| 100060429 | PlatformTooManyRequests | too many requests | request was rate limited | 429 | 否 |
| 100060500 | PlatformInternalServerError | internal server error | unexpected platform failure | 500 | 否 |
| 100060502 | PlatformBadGateway | bad gateway | upstream service returned an invalid response | 502 | 否 |
| 100060503 | PlatformServiceUnavailable | service unavailable | platform dependency is unavailable | 503 | 否 |
| 100060504 | PlatformGatewayTimeout | gateway timeout | platform dependency timed out | 504 | 否 |

## inlet

| 错误码 | Reason / 名称 | 消息模板 | 场景说明 | HTTP 状态 | SLA 统计 |
| ---: | --- | --- | --- | ---: | --- |
| 100060601 | InletRequestValidationFailed | invalid {field}: validation failed on {rule} | request field validation failed before app processing | 400 | 否 |
| 100061001 | InletRequestMissing | request is required | app handler received a nil request | 400 | 否 |
| 100061011 | InletNotFound | 记录不存在，请刷新后重试 | requested source, task, transfer, or file was not found | 404 | 否 |
| 100061021 | InletInvalidArgument | 请检查名称、目录和传输方向 | request parameters or location failed domain validation | 400 | 否 |
| 100061031 | InletBusy | 仍有任务使用此数据源，或传输正在进行 | resource is referenced by active tasks or transfers | 409 | 否 |
| 100061032 | InletConflict | 同名文件或目录已存在 | target file or directory already exists | 409 | 否 |
| 100061033 | InletNameConflict | 名称已被使用，请更换名称 | source or task name is already in use | 409 | 否 |
| 100061041 | InletPermissionDenied | 请在 DSM 共享文件夹权限中为「系统内部用户」inlet 授予读写权限 | permission denied accessing local DSM shared folder | 403 | 否 |
| 100061042 | InletPasswordRequired | 更改地址或账号时请重新输入密码 | password must be re-entered when changing WebDAV URL or username | 400 | 否 |
| 100061043 | InletTaskLocationChanged | 任务目录已变更，请从任务列表重新运行 | task source or target changed since the transfer job was created | 400 | 否 |
| 100061051 | InletCredentialKeyInvalid | 连接密钥无效，请恢复原密钥 | WebDAV credential key could not decrypt stored secret | 500 | 是 |
| 100061052 | InletOperationFailed | 操作失败，请稍后重试 | unexpected internal error during inlet operation | 500 | 是 |
