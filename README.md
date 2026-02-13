# Kratos Micro Starter

基于 [Kratos](https://go-kratos.dev/) v2 微服务框架的 Monorepo 脚手架，包含用户服务和订单服务两个示例，集成全套微服务基础设施。

## 技术栈

| 组件 | 技术选型 |
|------|---------|
| 微服务框架 | Kratos v2 |
| 通信协议 | gRPC + HTTP (双协议) |
| API 定义 | Protocol Buffers |
| 数据库 | PostgreSQL + GORM |
| 缓存 | Redis |
| 消息队列 | Kafka (KRaft 模式) |
| 服务注册/发现 | Etcd |
| 链路追踪 | OpenTelemetry + Jaeger |
| 依赖注入 | Wire |
| 认证 | JWT |
| 容器化 | Docker + Docker Compose |

## 项目结构

```
kratos-micro-starter/
├── api/                          # Protobuf API 定义 (共享)
│   ├── user/v1/                  # 用户服务接口
│   └── order/v1/                 # 订单服务接口
├── app/                          # 应用服务
│   ├── user/                     # 用户服务
│   │   ├── cmd/server/           # 入口 (main, wire)
│   │   ├── configs/              # 配置文件
│   │   ├── internal/
│   │   │   ├── biz/              # 业务逻辑层
│   │   │   ├── conf/             # 配置定义 (proto)
│   │   │   ├── data/             # 数据访问层
│   │   │   ├── server/           # HTTP/gRPC 服务器
│   │   │   └── service/          # 服务实现层
│   │   └── Dockerfile
│   └── order/                    # 订单服务 (同上结构)
├── pkg/                          # 共享工具包
│   └── middleware/auth/           # JWT 认证中间件
├── third_party/                  # 第三方 proto 依赖
├── scripts/                      # 脚本
├── docker-compose.yaml           # 本地开发环境
└── Makefile                      # 构建命令
```

## 架构图

```
                    ┌─────────┐
                    │  Client │
                    └────┬────┘
                         │ HTTP/gRPC
                ┌────────┴────────┐
                │                 │
        ┌───────▼──────┐  ┌──────▼───────┐
        │ User Service │  │ Order Service│
        │  :8000/:9000 │  │ :8001/:9001  │
        └──┬───┬───┬───┘  └──┬──┬──┬──┬──┘
           │   │   │         │  │  │  │
           │   │   │    gRPC │  │  │  │
           │   │   │◄────────┘  │  │  │
           │   │   │            │  │  │
    ┌──────▼┐ ┌▼───▼──┐  ┌─────▼┐ │ ┌▼──────┐
    │ Redis │ │Postgres│  │Kafka │ │ │Jaeger │
    └───────┘ └───────┘  └──────┘ │ └───────┘
                                  │
                              ┌───▼──┐
                              │ Etcd │
                              └──────┘
```

## 快速开始

### 前置要求

- Go 1.24+
- protoc (Protocol Buffers 编译器)
- Docker & Docker Compose (可选, 用于本地开发环境)

### 1. 安装工具链

```bash
make init
```

### 2. 一键启动基础设施 (Docker)

```bash
docker-compose up -d postgres redis etcd kafka jaeger
```

### 3. 运行服务

```bash
# 终端 1: 启动用户服务
make run-user

# 终端 2: 启动订单服务
make run-order
```

### 4. 测试接口

```bash
# 创建用户
curl -X POST http://localhost:8000/v1/users \
  -H "Content-Type: application/json" \
  -d '{"username":"alice","email":"alice@example.com","password":"123456"}'

# 获取用户列表
curl http://localhost:8000/v1/users?page=1&page_size=10

# 创建订单
curl -X POST http://localhost:8001/v1/orders \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <your-jwt-token>" \
  -d '{"user_id":1,"product_name":"Go Book","quantity":2,"price":59.9}'

# 获取订单
curl http://localhost:8001/v1/orders/1 \
  -H "Authorization: Bearer <your-jwt-token>"
```

### 5. Docker Compose 全栈启动

```bash
# 启动所有服务 (包含基础设施 + 应用服务)
docker-compose up -d

# 查看日志
docker-compose logs -f user-service order-service
```

## 常用命令

| 命令 | 说明 |
|------|------|
| `make init` | 安装 protoc 插件和开发工具 |
| `make api` | 生成 API proto 代码 (pb, grpc, http, errors) |
| `make conf` | 生成配置 proto 代码 |
| `make wire` | 生成 Wire 依赖注入代码 |
| `make build` | 构建所有服务到 bin/ 目录 |
| `make run-user` | 本地运行用户服务 |
| `make run-order` | 本地运行订单服务 |
| `make docker` | 构建 Docker 镜像 |
| `make all` | 生成所有代码并构建 |

## 服务端口

| 服务 | HTTP | gRPC |
|------|------|------|
| User Service | 8000 | 9000 |
| Order Service | 8001 | 9001 |

| 基础设施 | 端口 |
|----------|------|
| PostgreSQL | 5432 |
| Redis | 6379 |
| Etcd | 2379 |
| Kafka | 9092 |
| Jaeger UI | 16686 |
| Kafka UI | 8080 |

## 开发指南

### 新增服务

1. 在 `api/` 下创建新的 proto 定义
2. 运行 `make api` 生成代码
3. 在 `app/` 下创建新服务目录，参照 user/order 服务结构
4. 实现 biz -> data -> service -> server 各层
5. 编写 wire.go，运行 `make wire` 生成注入代码
6. 添加配置文件和 Dockerfile

### 分层架构

项目遵循 Clean Architecture / DDD 分层设计:

- **service**: 接口适配层，将 proto 请求/响应转换为领域模型
- **biz**: 业务逻辑层，定义领域模型和仓库接口
- **data**: 数据访问层，实现仓库接口 (DB, Cache, 消息队列, RPC)
- **server**: 传输层，配置 HTTP/gRPC 服务器和中间件

### 中间件

已集成的中间件:
- **Recovery**: 异常恢复
- **Logging**: 请求日志
- **Tracing**: 链路追踪 (OpenTelemetry)
- **Validate**: 参数校验
- **JWT Auth**: JWT 认证 (支持路由白名单)
- **Metadata**: 元数据传递

## License

MIT
