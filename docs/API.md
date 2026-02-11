# API 规范（v1）

本文档定义 DeviceOps 的响应约定与核心认证接口。

## 基础信息

- Base URL：`http://localhost:8080`
- 前缀：`/api/v1`

## 响应约定

所有接口返回 JSON。仅使用两个顶层字段：

- `message`：业务/校验反馈（4xx 及正常成功）
- `error`：系统/内部错误（仅 5xx）

### 示例

成功：

```json
{
  "message": "login success",
  "access_token": "..."
}
```

客户端错误（4xx）：

```json
{
  "message": "invalid email or password"
}
```

服务端错误（5xx）：

```json
{
  "error": "internal server error"
}
```

## 认证接口

### POST /api/v1/auth/register

邮箱 + 密码注册。

请求体：

```json
{
  "email": "you@example.com",
  "password": "P@ssw0rd!"
}
```

响应：

- 200：`{"message":"register success"}`
- 400：`{"message":"invalid email"}`
- 400：`{"message":"password must include a digit and a special character, at least 8 chars"}`
- 409：`{"message":"email already registered"}`
- 500：`{"error":"internal server error"}`

### POST /api/v1/auth/login

登录获取 access token 与 refresh token（Cookie）。

请求体：

```json
{
  "email": "you@example.com",
  "password": "P@ssw0rd!"
}
```

响应头：

- `Set-Cookie: refresh_token=...`

响应体：

```json
{
  "message": "login success",
  "access_token": "..."
}
```

响应：

- 200：如上 + refresh token cookie
- 400：`{"message":"invalid request body"}`
- 401：`{"message":"invalid email or password"}`
- 500：`{"error":"internal server error"}`

### POST /api/v1/auth/refresh

使用 refresh token（Cookie）刷新 access token。

请求：

- Cookie：`refresh_token`

响应（计划）：

```json
{
  "message": "refresh success",
  "access_token": "..."
}
```

响应：

- 200：如上
- 401：`{"message":"invalid refresh token"}`
- 500：`{"error":"internal server error"}`

## 备注

- 受保护接口需要 `Authorization: Bearer <token>`。
- refresh token 使用 HttpOnly Cookie 保存。
