数据源模型，保存本地 NAS 共享文件夹或远端 WebDAV 连接元数据与加密凭据。

| 字段 | 类型 | 格式 | 必填 | 默认值 | 说明 |
|---|---|---|---|---|---|
| `id` | `string` |  | 否 |  | 主键，本地源使用 nas:<path>，远端源使用 UUID |
| `name` | `string` |  | 否 |  | 数据源显示名称 |
| `path` | `string` |  | 否 |  | 本地 NAS 共享文件夹绝对路径，远端源为空 |
| `url` | `string` |  | 否 |  | 远端 WebDAV 服务地址，本地源为空 |
| `username` | `string` |  | 否 |  | 远端 WebDAV 账号 |
| `sealedSecret` | `string` | `Bytes` | 否 |  | 使用 AES-GCM 加密的 WebDAV 密码密文 |
| `createTime` | `string` | `Timestamp` | 否 |  | 创建时间 |
| `updateTime` | `string` | `Timestamp` | 否 |  | 最后更新时间 |
