同步任务模型，保存源目录与目标目录的映射关系。

| 字段 | 类型 | 格式 | 必填 | 默认值 | 说明 |
|---|---|---|---|---|---|
| `id` | `string` |  | 否 |  | 主键（UUIDv7） |
| `name` | `string` |  | 否 |  | 任务名称 |
| `sourceId` | `string` |  | 否 |  | 源数据源 ID |
| `sourcePath` | `string` |  | 否 | . | 相对源根目录的路径，根目录为 . |
| `targetSourceId` | `string` |  | 否 |  | 目标数据源 ID |
| `targetPath` | `string` |  | 否 | . | 相对目标根目录的路径，根目录为 . |
| `createTime` | `string` | `Timestamp` | 否 |  | 创建时间 |
| `updateTime` | `string` | `Timestamp` | 否 |  | 最后更新时间 |
