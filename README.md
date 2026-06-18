# API Gateway 部署说明

## 已完成的工作

### 后端（Go + Gin）
- ✅ 用户注册/登录（JWT 认证）
- ✅ API Key 管理（创建、查看、删除）
- ✅ 渠道管理（CRUD）
- ✅ OpenAI 兼容转发接口（`/v1/chat/completions`）
- ✅ 模型列表接口（`/v1/models`）
- ✅ 静态文件服务（前端页面）
- ✅ 预扣额度 + 结算系统
- ✅ 渠道选择和负载均衡

### 前端（Apple Monochrome Design）
- ✅ 设计系统 CSS（monochrome.css）
- ✅ 共享 JS 模块（api.js、auth.js）
- ✅ 用户端登录/注册页
- ✅ 用户端仪表盘
- ✅ 用户端 API Key 管理页
- ✅ 管理员登录页
- ✅ 管理端仪表盘
- ✅ 管理端用户管理页
- ✅ 管理端渠道管理页

## 文件结构

```
/workspace/api-gateway/
├── api-gateway              # 编译后的二进制文件
├── cmd/server/main.go      # 服务入口
├── internal/              # 内部包（handler、model、router 等）
├── web/                   # 前端文件
│   ├── shared/            # 共享资源
│   │   ├── css/monochrome.css
│   │   └── js/api.js、auth.js
│   ├── user/              # 用户端
│   │   ├── index.html     # 登录/注册
│   │   ├── dashboard.html # 仪表盘
│   │   └── tokens.html   # API Key 管理
│   └── admin/            # 管理端
│       ├── index.html      # 管理员登录
│       ├── dashboard.html  # 概览
│       ├── users.html      # 用户管理
│       └── channels.html  # 渠道管理
├── api-gateway.db         # SQLite 数据库（自动创建）
└── config.env             # 配置文件（可选）
```

## 快速启动

### 1. 启动后端服务
```bash
cd /workspace/api-gateway
./api-gateway
```

服务将在 `<http://localhost:8080>` 启动。

### 2. 访问前端页面
- **用户端**：`<http://localhost:8080/web/user/index.html>`
- **管理端**：`<http://localhost:8080/web/admin/index.html>`

### 3. 创建管理员账号
注册一个用户账号，然后手动修改数据库将其设为管理员：

```bash
sqlite3 api-gateway.db "UPDATE users SET role=1 WHERE username='your_username';"
```

或者，在 `internal/service/user/service.go` 的 `Register` 函数中，将第一个注册用户自动设为管理员。

## 配置说明

可以通过环境变量或 `config.env` 文件配置：

```env
SERVER_PORT=8080          # 服务端口
GIN_MODE=debug            # Gin 模式（debug/release）
DB_PATH=api-gateway.db   # 数据库路径
JWT_SECRET=your-secret    # JWT 密钥
JWT_EXPIRE=168           # JWT 过期时间（小时）
DEFAULT_QUOTA=1000000    # 默认注册用户配额
```

## 下一步工作（待完成）

### 后端 API 补充
1. **日志查询 API**（`GET /api/v1/admin/logs`）
2. **用量统计 API**（`GET /api/v1/admin/stats/*`）
3. **编辑 API Key**（`PUT /api/v1/tokens/:id`）
4. **渠道测试 API**（`POST /api/v1/admin/channels/:id/test`）

### 前端页面补充
1. **用户端用量统计页**（`/web/user/usage.html`）
2. **管理端日志查询页**（`/web/admin/logs.html`）
3. **响应式设计优化**（移动端适配）
4. **Toast 通知组件**（替换 alert）

### 功能完善
1. **Redemption code 管理**（兑换码充值）
2. **模型映射可视化编辑**
3. **用量图表**（引入轻量图表库）
4. **Docker 部署支持**

## 设计风格说明

前端使用了 **Apple Monochrome Design** 风格：
- 纯黑白灰配色（零饱和度）
- 药丸形按钮（9999px 圆角）
- 17px 基准字号 + 负字距
- 光泽扫过动效（hover）
- 滚动渐入动效（IntersectionObserver）
- 按下缩放交互（scale 0.96）

## 技术栈

### 后端
- Go 1.21+
- Gin Web Framework
- SQLite（GORM）
- JWT 认证
- bcrypt 密码加密

### 前端
- 纯 HTML/CSS/JS（无框架依赖）
- Apple Monochrome Design 设计系统
- Fetch API（与后端通信）

## 测试建议

1. **注册/登录流程**：访问用户端，注册新账号并登录
2. **创建 API Key**：登录后创建第一个 API Key（注意：Key 只显示一次）
3. **测试转发接口**：用创建的 API Key 调用 `/v1/chat/completions`
4. **管理端配置**：登录管理端，添加渠道（配置火山方舟等）
5. **查看用量**：在用户端查看 API Key 的用量统计

## 常见问题

### 1. 前端页面无法访问
- 检查后端是否启动
- 检查 `main.go` 中是否正确配置了 `r.Static()`
- 查看后端日志（`<http://localhost:8080/health>` 是否返回 `{"status":"ok"}`）

### 2. 转发接口返回 500
- 检查渠道配置是否正确（Base URL、API Key）
- 检查模型映射是否正确
- 查看后端日志（`/tmp/api-gateway.log`）

### 3. 静态文件服务不工作
- 确保 `web/` 目录与 `api-gateway` 二进制文件在同一目录
- 或者修改 `main.go` 中的路径为绝对路径

## 生产部署建议

1. **使用 Nginx 反向代理**（HTTPS + 负载均衡）
2. **修改 JWT_SECRET**（使用强密钥）
3. **启用 Gin Release 模式**（`GIN_MODE=release`）
4. **配置 CORS**（如果前端域名与 API 不同）
5. **数据库备份**（定期备份 SQLite 文件）
6. **日志轮转**（使用 `logrotate` 管理日志文件）

---

**当前状态**：MVP 核心功能已完成，可以进行基本测试和演示。剩余功能（日志查询、用量统计、兑换码管理）可按需逐步实现。
