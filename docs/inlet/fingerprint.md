远端文件指纹缓存模型，仅在存在强 ETag 时复用 SHA-256 校验结果。

| 字段 | 类型 | 格式 | 必填 | 默认值 | 说明 |
|---|---|---|---|---|---|
| `id` | `string` |  | 否 |  | 主键，source_id 与远端路径的 SHA-256 十六进制 |
| `versionHash` | `string` |  | 否 |  | ETag、大小与修改时间的 SHA-256 十六进制 |
| `digestHash` | `string` |  | 否 |  | 远端文件内容的 SHA-256 十六进制 |
| `createTime` | `string` | `Timestamp` | 否 |  | 创建时间 |
| `updateTime` | `string` | `Timestamp` | 否 |  | 最后更新时间 |
