# OTP Receiver

一个基于 Go 编写的 OTP 验证码接收服务，支持：

- 通过 IMAP 自动拉取邮件并提取验证码
- REST API 查询最新验证码
- 内置 TOTP 生成接口
- SQLite 默认存储（可扩展到 PostgreSQL）

## 项目结构

```
otp-receiver/
├── cmd/
│   └── server/           # 程序入口
├── internal/
│   ├── api/              # HTTP Handler 及路由
│   ├── model/            # 数据库模型
│   ├── repository/       # 数据库操作层
│   ├── service/          # 业务逻辑层
│   └── worker/           # IMAP 邮件拉取 Worker
├── pkg/
│   ├── config/           # 配置加载
│   └── database/         # 数据库初始化
├── config.yaml           # 配置文件
├── Dockerfile
└── Makefile
```

## 快速开始

### 1. 安装依赖

```bash
go mod tidy
```

> SQLite 已切换为纯 Go 驱动（modernc），默认无需安装 GCC/CGO 工具链。

### 2. 配置邮箱

编辑 `config.yaml`：

```yaml
imap:
  host: "imap.gmail.com"
  port: 993
  use_tls: true
  username: "your@gmail.com"
  password: "your-app-password"   # Gmail 使用 App Password
  mailbox: "INBOX"
  poll_seconds: 15
  default_target: "your@gmail.com"
```

### 3. 启动服务

```bash
make run
```

或直接运行：

```bash
go run ./cmd/server -config config.yaml
```

服务启动后会同时：
- 在 `:8080` 监听 HTTP 请求
- 每 15 秒从 IMAP 拉取未读邮件并解析验证码

## API 文档

### 获取最新验证码

```
GET /api/v1/otp/latest?target=your@gmail.com
```

**成功响应：**

```json
{
  "target": "your@gmail.com",
  "code": "123456",
  "source": "imap",
  "subject": "Your verification code",
  "received_at": "2024-05-01T12:00:00Z"
}
```

### 生成 TOTP

```
GET /api/v1/otp/totp?secret=JBSWY3DPEHPK3PXP
```

**成功响应：**

```json
{
  "code": "123456"
}
```

### 健康检查

```
GET /healthz
```

## Docker

```bash
docker build -t otp-receiver .
docker run -p 8080:8080 \
  -v $(pwd)/config.yaml:/app/config.yaml \
  -v $(pwd)/data:/app/data \
  otp-receiver
```

## 切换到 PostgreSQL

修改 `config.yaml` 中 database 节：

```yaml
database:
  driver: "postgres"
  dsn: "host=localhost user=postgres password=secret dbname=otp_db port=5432 sslmode=disable"
```

## 邮件验证码提取规则

默认正则：`\b\d{4,8}\b`，匹配正文中第一个 4-8 位纯数字串。可在 `internal/service/otp_service.go` 中修改。
