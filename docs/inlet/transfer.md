传输作业模型，记录单次文件传输或同步任务的执行状态与进度。

| 字段 | 类型 | 格式 | 必填 | 默认值 | 说明 |
|---|---|---|---|---|---|
| `id` | `string` |  | 否 |  | 主键（UUIDv7，按时间有序） |
| `taskId` | `string` |  | 否 |  | 关联的任务 ID，手动传输为空 |
| `sourceId` | `string` |  | 否 |  | 源数据源 ID |
| `sourcePath` | `string` |  | 否 |  | 源相对路径 |
| `targetSourceId` | `string` |  | 否 |  | 目标数据源 ID |
| `targetPath` | `string` |  | 否 |  | 目标相对路径 |
| `status` | `string` |  | 否 | queued | 状态：queued/running/done/conflict/failed/canceled/interrupted |
| `updatedMs` | `integer` | `Int64` | 否 | 0 | 业务更新时间（Unix 毫秒） |
| `bytes` | `integer` | `Int64` | 否 | 0 | 已传输字节数 |
| `total` | `integer` | `Int64` | 否 | 0 | 预计总字节数 |
| `copied` | `integer` | `Int32` | 否 | 0 | 已复制文件数 |
| `skipped` | `integer` | `Int32` | 否 | 0 | 已跳过文件数 |
| `conflicts` | `integer` | `Int32` | 否 | 0 | 冲突文件数 |
| `failed` | `integer` | `Int32` | 否 | 0 | 失败文件数 |
| `detailsJson` | `string` |  | 否 | [] | 错误或冲突明细字符串数组的 JSON 序列化 |
| `current` | `string` |  | 否 |  | 当前正在处理的文件路径 |
| `sourceName` | `string` |  | 否 |  | 源数据源名称快照 |
| `targetName` | `string` |  | 否 |  | 目标数据源名称快照 |
| `policy` | `string` |  | 否 | preserve | 冲突策略：preserve/resume |
| `retryOf` | `string` |  | 否 |  | 重试来源的传输作业 ID |
| `phase` | `string` |  | 否 |  | 当前阶段：scan/verify_local/verify_remote/transfer |
| `fileSize` | `integer` | `Int64` | 否 | 0 | 当前文件大小（字节） |
| `fileBytes` | `integer` | `Int64` | 否 | 0 | 当前文件已处理字节数 |
| `createTime` | `string` | `Timestamp` | 否 |  | 创建时间 |
| `updateTime` | `string` | `Timestamp` | 否 |  | 最后更新时间 |
