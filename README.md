# 缓存服务（cache-service）

一个纯 Go 标准库（`net/http` + 标准库，零第三方依赖）实现的缓存服务后端。支持命名空间隔离、TTL 过期、LRU 淘汰、TTL 策略约束、淘汰记录与命中率统计。

## 技术栈

- 语言：Go 1.22+
- 依赖：仅标准库
- 存储：内存（进程内，线程安全）

## 运行

```bash
cd origin
go run ./cmd/server
# 或
go build -o server ./cmd/server && ./server
```

服务默认监听 `:8080`，可通过环境变量 `PORT` 或 `ADDR` 覆盖。

## 统一响应

```json
{"code":0,"message":"ok","data":{}}
```

错误映射：`ValidationError→400`、`ErrNotFound→404`、`ErrConflict→409`、其他→500。

## 核心机制

- **命名空间隔离**：每个命名空间独立管理条目，有最大条目数 `max_entries`。
- **TTL 过期**：读取时判断 `expires_at`，过期条目自动删除并记录 `expired` 淘汰。
- **LRU 淘汰**：新增条目导致容量超限时，淘汰最近最少访问（`last_access_at` 最久）的条目。
- **TTL 策略**：每个命名空间可绑定一条策略，约束写入 TTL 不超过 `max_ttl`，未指定时用 `default_ttl`。
- **命中统计**：每次读写按天累计命中/未命中，可算命中率。
- **生命周期编排**：覆盖请求取消、重试提交、资源回滚、异步快照、状态版本、事件发布和租户隔离。

## API 一览

### 命名空间 Namespace

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | `/api/namespaces` | 创建命名空间 |
| GET | `/api/namespaces` | 命名空间列表（筛选 status/keyword） |
| GET | `/api/namespaces/{id}` | 查询命名空间 |
| PUT | `/api/namespaces/{id}` | 更新命名空间 |
| DELETE | `/api/namespaces/{id}` | 删除命名空间 |
| POST | `/api/namespaces/{id}/disable` | 禁用并清空条目 |

### 缓存条目 Entry

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/api/namespaces/{id}/entries/{key}` | 读取缓存 |
| PUT | `/api/namespaces/{id}/entries/{key}` | 写入缓存（body: value/ttl） |
| DELETE | `/api/namespaces/{id}/entries/{key}` | 删除缓存 |
| GET | `/api/entries` | 条目列表（筛选 namespace_id/key） |
| POST | `/api/namespaces/{id}/entries/batch-delete-expired` | 批量删除过期条目 |

### TTL 策略 TTLPolicy

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | `/api/ttl-policies` | 创建策略 |
| GET | `/api/ttl-policies` | 策略列表（?namespace_id=） |
| GET | `/api/ttl-policies/{id}` | 查询策略 |
| PUT | `/api/ttl-policies/{id}` | 更新策略 |
| DELETE | `/api/ttl-policies/{id}` | 删除策略 |

### 淘汰记录 EvictionRecord

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/api/eviction-records` | 淘汰记录列表（筛选 namespace_id/reason） |

### 命中统计 HitStat

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/api/hit-stats` | 命中统计（筛选 namespace_id/date） |

### 客户端 Client

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | `/api/clients` | 创建客户端 |
| GET | `/api/clients` | 客户端列表（筛选 status/keyword） |
| GET | `/api/clients/{id}` | 查询客户端 |
| PUT | `/api/clients/{id}` | 更新客户端 |
| DELETE | `/api/clients/{id}` | 删除客户端 |

### 统计 Stats

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/api/stats/overview` | 总览 |
| GET | `/api/stats/top-keys` | 访问最频繁的键（?limit=N） |
| GET | `/api/stats/namespace-entries` | 各命名空间条目数 |

## 项目结构

```
origin/
├── cmd/server/main.go        # 入口：配置、装配、优雅关闭
├── internal/
│   ├── app/app.go            # 依赖装配
│   ├── config/config.go      # 环境变量配置
│   ├── model/                # 领域模型 + 校验
│   ├── store/                # Store 接口 + 内存实现
│   ├── lifecycle/            # 跨层请求生命周期与状态编排
│   ├── service/              # 业务逻辑（TTL/LRU/统计）
│   └── handler/              # 路由 + 中间件 + 处理器
└── pkg/                      # httpx / idgen / logger 通用包
```
