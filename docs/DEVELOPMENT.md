# API Gateway 开发计划

## 任务进度

- [x] 任务1：项目初始化与数据库搭建（已完成）
- [ ] 任务2：用户注册/登录系统
- [ ] 任务3：API Key 生成与管理
- [ ] 任务4：OpenAI 兼容转发接口
- [ ] 任务5：管理端基础功能

---

## 任务2：用户注册/登录系统

### 目标
实现完整的用户认证系统，包括注册、登录、JWT 生成和验证。

### 需要完成的工作

#### 后端（已完成 80%）
- [x] 用户注册 API
- [x] 用户登录 API
- [x] JWT 生成和验证中间件
- [x] 密码 bcrypt 加密
- [ ] 邮箱验证（可选，MVP 可跳过）
- [ ] 注册开关（从配置读取 `enable_register`）

#### 前端（待开发）
- [ ] 注册页面（React + Ant Design）
- [ ] 登录页面
- [ ] Token 存储（localStorage）
- [ ] 路由守卫（未登录跳转登录页）

### API 接口

```
POST /api/v1/auth/register
{
  "username": "test",
  "password": "123456",
  "email": "test@example.com"
}

POST /api/v1/auth/login
{
  "username": "test",
  "password": "123456"
}

GET /api/v1/auth/me
Header: Authorization: Bearer <jwt_token>
```

### 验收标准
- [ ] 能注册新用户（用户名/邮箱唯一）
- [ ] 能登录获取 JWT
- [ ] 访问需要认证的 API 能正确返回 401/403
- [ ] 前端注册/登录页面正常工作

---

## 任务3：API Key 生成与管理

### 目标
让用户能创建、查看、删除 API Key，并用 API Key 调用转发接口。

### 需要完成的工作

#### 后端（已完成 60%）
- [x] Token CRUD API
- [x] API Key 生成算法（sk- + 48位随机字符）
- [ ] 额度预扣和结算逻辑
- [ ] API Key 认证中间件（已完成）
- [ ] Token 额度扣除逻辑

#### 前端（待开发）
- [ ] API Key 管理页面
- [ ] 创建 API Key 对话框
- [ ] 显示/复制 API Key
- [ ] 删除确认对话框

### API 接口

```
GET /api/v1/tokens
Header: Authorization: Bearer <jwt_token>

POST /api/v1/tokens
{
  "name": "My API Key",
  "remain_quota": 100000,
  "models": "[\"gpt-3.5-turbo\"]",
  "expired_days": 30
}

DELETE /api/v1/tokens/:id
```

### 验收标准
- [ ] 用户能创建、查看、删除 API Key
- [ ] 用 API Key 能调用转发接口（/v1/chat/completions）
- [ ] 额度扣减正确

---

## 任务4：OpenAI 兼容转发接口

### 目标
实现 OpenAI 兼容的转发接口，将请求转发到火山方舟（或其他后端）。

### 需要完成的工作

#### 后端（已完成 10%）
- [ ] 实现 `/v1/chat/completions` 接口
- [ ] 实现 OpenAI Adaptor（请求/响应转换）
- [ ] 集成渠道配置（从数据库读取 Channel）
- [ ] 支持 SSE 流式响应
- [ ] 实现额度计算和日志记录
- [ ] 错误重试机制（429/5xx 自动换渠道）

#### 前端（待开发）
- [ ] 用户端 Dashboard 页面
- [ ] 用量统计图表
- [ ] API 文档页面

### API 接口

```
POST /v1/chat/completions
Header: Authorization: Bearer <api_key>
{
  "model": "gpt-3.5-turbo",
  "messages": [{"role": "user", "content": "Hello"}],
  "stream": true
}
```

### 转发流程

```
客户端请求
  ↓
TokenAuth (验证 API Key)
  ↓
QuotaCheck (预扣额度)
  ↓
Distributor (选择渠道)
  ↓
OpenAI Adaptor (协议转换)
  ↓
后端 API (火山方舟/OpenAI/...)
  ↓
Response Handler (处理响应)
  ↓
QuotaSettle (结算额度)
  ↓
Log Recording (记录日志)
  ↓
返回客户端
```

### 验收标准
- [ ] 用 OpenAI SDK 能成功调用
- [ ] 流式响应正常
- [ ] 额度正确扣减
- [ ] 日志正确记录
- [ ] 能在管理端切换后端渠道

---

## 任务5：管理端基础功能

### 目标
实现管理端基础功能，让管理员能管理用户、渠道和查看用量统计。

### 需要完成的工作

#### 后端（已完成 20%）
- [x] 用户管理 API（列表、详情、更新）
- [ ] 渠道管理 API（CRUD、测试）
- [ ] 用量统计 API
- [ ] 管理员登录页面

#### 前端（待开发）
- [ ] 管理端登录页面
- [ ] Dashboard 页面（总览统计）
- [ ] 用户管理页面
- [ ] 渠道管理页面
- [ ] 用量统计页面

### API 接口

```
GET /api/v1/admin/users
Header: Authorization: Bearer <jwt_token>(管理员)

GET /api/v1/admin/channels

POST /api/v1/admin/channels
{
  "type": 3,
  "name": "火山方舟",
  "key": "your-api-key",
  "base_url": "https://ark.cn-beijing.volces.com/api/v3",
  "models": "[\"doubao-lite\",\"doubao-pro\"]"
}

GET /api/v1/admin/stats/overview
```

### 验收标准
- [ ] 管理员能登录管理端
- [ ] 能查看所有用户
- [ ] 能添加新的后端渠道
- [ ] 能查看用量统计图表

---

## 下一步

1. **完成任务2**：完善用户注册/登录系统（邮箱验证、注册开关）
2. **开始前端开发**：创建管理后台前端（React + Ant Design）
3. **完成任务3**：实现 API Key 管理功能
4. **完成任务4**：实现 OpenAI 兼容转发接口
5. **完成任务5**：实现管理端基础功能

---

**当前进度**：任务1 已完成，后端基础框架已搭建，可以进行前端开发和转发接口实现了。
