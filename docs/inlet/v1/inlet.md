# Inlet Service

服务：`inlet.v1.InletService`

## HTTP 约定

- 请求 Body、Query 参数和响应数据使用 JSON。
- 响应 `Content-Type` 为 `application/json; charset=utf-8`。
- Body、Query 参数和响应字段名使用 `lowerCamelCase`；Path 参数以 URI 模板中的名称为准。
- `FieldMask` 使用逗号分隔的 `lowerCamelCase` 字段路径，例如 `displayName,description`。
- `Timestamp` 字段使用带时区的 RFC3339 字符串，例如 `2026-08-12T10:30:00.000+08:00`。

## 错误响应

默认 HTTP 模式下，错误响应格式为：

```json
{
  "code": "100060400",
  "message": "bad request"
}
```

| 字段 | 类型 | 说明 |
|---|---|---|
| `code` | string | fino 业务错误码 |
| `message` | string | 错误说明 |
| `details` | array | 可选的错误详情 |

HTTP 状态码与业务错误码分别表达传输状态和业务错误。

## Get Workspace

### 请求路径

```http
GET /inlet/v1/workspace
```

### 请求参数

### 返回值

#### 返回对象

| 字段 | 类型 | 格式 | 必填 | 默认值 | 说明 |
|---|---|---|---|---|---|
| `shares` | `Array<string>` |  | 否 |  |  |
| `sources` | `Array<inlet.v1.SourceView>` |  | 否 |  |  |
| `tasks` | `Array<inlet.v1.TaskView>` |  | 否 |  |  |


## Save Root

### 请求路径

```http
POST /inlet/v1/roots/save
```

### 请求参数

#### Body 请求对象

| 字段 | 类型 | 格式 | 必填 | 默认值 | 说明 |
|---|---|---|---|---|---|
| `path` | `string` |  | 否 |  |  |

### 返回值

#### 返回对象

对象为空


## Save Connection

### 请求路径

```http
POST /inlet/v1/connections/save
```

### 请求参数

#### Body 请求对象

| 字段 | 类型 | 格式 | 必填 | 默认值 | 说明 |
|---|---|---|---|---|---|
| `id` | `string` |  | 否 |  |  |
| `name` | `string` |  | 否 |  |  |
| `url` | `string` |  | 否 |  |  |
| `username` | `string` |  | 否 |  |  |
| `password` | `string` |  | 否 |  |  |

### 返回值

#### 返回对象

对象为空


## Remove Source

### 请求路径

```http
POST /inlet/v1/sources/remove
```

### 请求参数

#### Body 请求对象

| 字段 | 类型 | 格式 | 必填 | 默认值 | 说明 |
|---|---|---|---|---|---|
| `id` | `string` |  | 否 |  |  |

### 返回值

#### 返回对象

对象为空


## List Files

### 请求路径

```http
POST /inlet/v1/files/list
```

### 请求参数

#### Body 请求对象

| 字段 | 类型 | 格式 | 必填 | 默认值 | 说明 |
|---|---|---|---|---|---|
| `location` | `inlet.v1.Location` |  | 否 |  |  |

### 返回值

#### 返回对象

| 字段 | 类型 | 格式 | 必填 | 默认值 | 说明 |
|---|---|---|---|---|---|
| `files` | `Array<inlet.v1.FileView>` |  | 否 |  |  |


## Create Folder

### 请求路径

```http
POST /inlet/v1/files/create
```

### 请求参数

#### Body 请求对象

| 字段 | 类型 | 格式 | 必填 | 默认值 | 说明 |
|---|---|---|---|---|---|
| `location` | `inlet.v1.Location` |  | 否 |  |  |

### 返回值

#### 返回对象

对象为空


## Rename File

### 请求路径

```http
POST /inlet/v1/files/rename
```

### 请求参数

#### Body 请求对象

| 字段 | 类型 | 格式 | 必填 | 默认值 | 说明 |
|---|---|---|---|---|---|
| `location` | `inlet.v1.Location` |  | 否 |  |  |
| `name` | `string` |  | 否 |  |  |

### 返回值

#### 返回对象

对象为空


## Delete File

### 请求路径

```http
POST /inlet/v1/files/delete
```

### 请求参数

#### Body 请求对象

| 字段 | 类型 | 格式 | 必填 | 默认值 | 说明 |
|---|---|---|---|---|---|
| `location` | `inlet.v1.Location` |  | 否 |  |  |

### 返回值

#### 返回对象

对象为空


## Save Task

### 请求路径

```http
POST /inlet/v1/tasks/save
```

### 请求参数

#### Body 请求对象

| 字段 | 类型 | 格式 | 必填 | 默认值 | 说明 |
|---|---|---|---|---|---|
| `id` | `string` |  | 否 |  |  |
| `name` | `string` |  | 否 |  |  |
| `source` | `inlet.v1.Location` |  | 否 |  |  |
| `target` | `inlet.v1.Location` |  | 否 |  |  |

### 返回值

#### 返回对象

对象为空


## Delete Task

### 请求路径

```http
POST /inlet/v1/tasks/delete
```

### 请求参数

#### Body 请求对象

| 字段 | 类型 | 格式 | 必填 | 默认值 | 说明 |
|---|---|---|---|---|---|
| `id` | `string` |  | 否 |  |  |

### 返回值

#### 返回对象

对象为空


## Run Task

### 请求路径

```http
POST /inlet/v1/tasks/run
```

### 请求参数

#### Body 请求对象

| 字段 | 类型 | 格式 | 必填 | 默认值 | 说明 |
|---|---|---|---|---|---|
| `id` | `string` |  | 否 |  |  |

### 返回值

#### 返回对象

对象为空


## Enqueue Transfer

### 请求路径

```http
POST /inlet/v1/transfers/add
```

### 请求参数

#### Body 请求对象

| 字段 | 类型 | 格式 | 必填 | 默认值 | 说明 |
|---|---|---|---|---|---|
| `sources` | `Array<inlet.v1.Location>` |  | 否 |  |  |
| `target` | `inlet.v1.Location` |  | 否 |  |  |

### 返回值

#### 返回对象

对象为空


## List Transfers

### 请求路径

```http
GET /inlet/v1/transfers
```

### 请求参数

#### Query 参数

| 参数名 | 参数类型 | 格式类型 | 是否必须 | 默认值 | 说明 |
|---|---|---|---|---|---|
| `before` | `string` |  | 否 |  |  |
| `taskId` | `string` |  | 否 |  |  |
| `limit` | `integer` | `Int32` | 否 |  |  |

### 返回值

#### 返回对象

| 字段 | 类型 | 格式 | 必填 | 默认值 | 说明 |
|---|---|---|---|---|---|
| `transfers` | `Array<inlet.v1.TransferView>` |  | 否 |  |  |
| `nextBefore` | `string` |  | 否 |  |  |
| `activeCount` | `integer` | `Int32` | 否 |  |  |
| `running` | `inlet.v1.TransferView` |  | 否 |  |  |
| `latestTasks` | `Array<inlet.v1.TransferView>` |  | 否 |  |  |
| `completionId` | `string` |  | 否 |  |  |
| `completionStatus` | `string` |  | 否 |  |  |


## Cancel Transfer

### 请求路径

```http
POST /inlet/v1/transfers/cancel
```

### 请求参数

#### Body 请求对象

| 字段 | 类型 | 格式 | 必填 | 默认值 | 说明 |
|---|---|---|---|---|---|
| `id` | `string` |  | 否 |  |  |

### 返回值

#### 返回对象

对象为空


## Retry Transfer

### 请求路径

```http
POST /inlet/v1/transfers/retry
```

### 请求参数

#### Body 请求对象

| 字段 | 类型 | 格式 | 必填 | 默认值 | 说明 |
|---|---|---|---|---|---|
| `id` | `string` |  | 否 |  |  |

### 返回值

#### 返回对象

对象为空


## Clear Transfer

### 请求路径

```http
POST /inlet/v1/transfers/clear
```

### 请求参数

#### Body 请求对象

| 字段 | 类型 | 格式 | 必填 | 默认值 | 说明 |
|---|---|---|---|---|---|
| `id` | `string` |  | 否 |  |  |
| `finished` | `boolean` |  | 否 |  |  |

### 返回值

#### 返回对象

对象为空


## 数据模型

### `inlet.v1.SourceView`

| 字段 | 类型 | 格式 | 必填 | 默认值 | 说明 |
|---|---|---|---|---|---|
| `id` | `string` |  | 否 |  |  |
| `name` | `string` |  | 否 |  |  |
| `path` | `string` |  | 否 |  |  |
| `url` | `string` |  | 否 |  |  |
| `username` | `string` |  | 否 |  |  |
| `access` | `string` |  | 否 |  |  |

### `inlet.v1.TaskView`

| 字段 | 类型 | 格式 | 必填 | 默认值 | 说明 |
|---|---|---|---|---|---|
| `id` | `string` |  | 否 |  |  |
| `name` | `string` |  | 否 |  |  |
| `source` | `inlet.v1.Location` |  | 否 |  |  |
| `target` | `inlet.v1.Location` |  | 否 |  |  |

### `inlet.v1.Location`

| 字段 | 类型 | 格式 | 必填 | 默认值 | 说明 |
|---|---|---|---|---|---|
| `sourceId` | `string` |  | 否 |  |  |
| `path` | `string` |  | 否 |  |  |

### `inlet.v1.FileView`

| 字段 | 类型 | 格式 | 必填 | 默认值 | 说明 |
|---|---|---|---|---|---|
| `name` | `string` |  | 否 |  |  |
| `directory` | `boolean` |  | 否 |  |  |
| `size` | `integer` | `Int64` | 否 |  |  |
| `modified` | `integer` | `Int64` | 否 |  |  |

### `inlet.v1.TransferView`

| 字段 | 类型 | 格式 | 必填 | 默认值 | 说明 |
|---|---|---|---|---|---|
| `id` | `string` |  | 否 |  |  |
| `taskId` | `string` |  | 否 |  |  |
| `source` | `inlet.v1.Location` |  | 否 |  |  |
| `target` | `inlet.v1.Location` |  | 否 |  |  |
| `status` | `string` |  | 否 |  |  |
| `updated` | `integer` | `Int64` | 否 |  |  |
| `bytes` | `integer` | `Int64` | 否 |  |  |
| `total` | `integer` | `Int64` | 否 |  |  |
| `copied` | `integer` | `Int32` | 否 |  |  |
| `skipped` | `integer` | `Int32` | 否 |  |  |
| `conflicts` | `integer` | `Int32` | 否 |  |  |
| `failed` | `integer` | `Int32` | 否 |  |  |
| `details` | `Array<string>` |  | 否 |  |  |
| `current` | `string` |  | 否 |  |  |
| `sourceName` | `string` |  | 否 |  |  |
| `targetName` | `string` |  | 否 |  |  |
| `policy` | `string` |  | 否 |  |  |
| `retryOf` | `string` |  | 否 |  |  |
| `phase` | `string` |  | 否 |  |  |
| `fileSize` | `integer` | `Int64` | 否 |  |  |
| `fileBytes` | `integer` | `Int64` | 否 |  |  |
