# 剪贴板（clipboard-service）

跨设备剪贴板同步服务，管理剪贴条目、分组、标签、设备与过期策略。

> 纯 Go 标准库实现（net/http + 标准库），零第三方依赖，开箱即跑。

## 运行

```bash
go run ./cmd/server
```

环境变量：`PORT`（默认 8080）、`ADDR`（覆盖监听地址）、`MAX_PAGE_SIZE`（默认 100）、`LOG_LEVEL`（debug/info/warn/error）。

## 统一响应格式

```json
{"code":0,"message":"ok","data":...}
```
错误映射：校验失败 400、不存在 404、冲突 409、其他 500。

## API 一览

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | /api/stats/overview | 全局概览统计 |
| POST | /api/entries | 创建剪贴条目 |
| GET | /api/entries | 分页查询剪贴条目 |
| GET | /api/entries/{id} | 查询单个剪贴条目 |
| PUT | /api/entries/{id} | 更新剪贴条目 |
| DELETE | /api/entries/{id} | 删除剪贴条目 |
| POST | /api/entries/{id}/transition | 状态流转 |
| POST | /api/groups | 创建分组 |
| GET | /api/groups | 分页查询分组 |
| GET | /api/groups/{id} | 查询单个分组 |
| PUT | /api/groups/{id} | 更新分组 |
| DELETE | /api/groups/{id} | 删除分组 |
| POST | /api/groups/{id}/transition | 状态流转 |
| POST | /api/tags | 创建标签 |
| GET | /api/tags | 分页查询标签 |
| GET | /api/tags/{id} | 查询单个标签 |
| PUT | /api/tags/{id} | 更新标签 |
| DELETE | /api/tags/{id} | 删除标签 |
| POST | /api/tags/{id}/transition | 状态流转 |
| POST | /api/sync-logs | 创建同步记录 |
| GET | /api/sync-logs | 分页查询同步记录 |
| GET | /api/sync-logs/{id} | 查询单个同步记录 |
| PUT | /api/sync-logs/{id} | 更新同步记录 |
| DELETE | /api/sync-logs/{id} | 删除同步记录 |
| POST | /api/expiry-rules | 创建过期策略 |
| GET | /api/expiry-rules | 分页查询过期策略 |
| GET | /api/expiry-rules/{id} | 查询单个过期策略 |
| PUT | /api/expiry-rules/{id} | 更新过期策略 |
| DELETE | /api/expiry-rules/{id} | 删除过期策略 |
| POST | /api/expiry-rules/{id}/transition | 状态流转 |
| POST | /api/devices | 创建设备 |
| GET | /api/devices | 分页查询设备 |
| GET | /api/devices/{id} | 查询单个设备 |
| PUT | /api/devices/{id} | 更新设备 |
| DELETE | /api/devices/{id} | 删除设备 |
| POST | /api/devices/{id}/transition | 状态流转 |

## 领域实体

- **剪贴条目**（Entry）：标题、内容、分组ID、标签、大小(字节)
  - 状态：active/archived/pinned
- **分组**（Group）：名称、颜色、排序值
  - 状态：active/archived
  - 唯一约束：Name
- **标签**（Tag）：名称、颜色、使用次数
  - 状态：active/archived
  - 唯一约束：Name
- **同步记录**（SyncLog）：设备ID、条目数、错误信息
- **过期策略**（ExpiryRule）：名称、保留天数、大小上限(字节)
  - 状态：enabled/disabled
  - 唯一约束：Name
- **设备**（Device）：名称、平台
  - 状态：online/offline

## 项目结构

```
origin/
├── cmd/server/main.go        # 入口
├── internal/
│   ├── app/ config/ model/ store/ service/ handler/
└── pkg/ httpx/ idgen/ logger/
```