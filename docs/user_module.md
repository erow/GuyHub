# GuyHub 用户模块文档

## 1. 模块概述
用户模块提供了用户注册、登录、个人信息管理、邮箱验证、退出登录等核心功能，是整个平台的基础模块。

## 2. 环境配置

### 2.1 依赖服务
- PostgreSQL 15+：存储用户核心数据
- Redis 7+：存储令牌黑名单、邮箱验证码
- SMTP邮件服务：发送邮箱验证码

### 2.2 环境变量配置
参考项目根目录下的 `.env.example` 文件，配置以下参数：
```env
# PostgreSQL配置
DB_HOST=127.0.0.1
DB_PORT=5432
DB_USER=guyhub
DB_PASSWORD=guyhub123
DB_NAME=guyhub
DB_SSL_MODE=disable

# Redis配置
REDIS_HOST=127.0.0.1
REDIS_PORT=6379
REDIS_PASSWORD=
REDIS_DB=0

# SMTP邮件配置
SMTP_HOST=smtp.qq.com
SMTP_PORT=587
SMTP_USER=your_email@qq.com
SMTP_PASSWORD=your_email_smtp_password
SMTP_FROM_NAME=GuyHub
SMTP_FROM_EMAIL=your_email@qq.com
```

### 2.3 快速启动依赖服务
使用项目根目录下的`docker-compose.yml`一键启动PostgreSQL和Redis：
```bash
docker-compose up -d
```

## 3. 接口文档

### 3.1 用户注册
**接口地址**：`POST /api/user/register`
**请求参数**：
| 字段名 | 类型 | 必填 | 说明 |
|--------|------|------|------|
| username | string | 是 | 用户名，长度3-20位 |
| email | string | 是 | 邮箱地址 |
| password | string | 是 | 密码，长度6-32位 |
| avatar | string | 否 | 头像URL |

**返回示例**：
```json
{
  "code": 200,
  "msg": "注册成功",
  "data": {
    "id": 1,
    "username": "testuser",
    "email": "test@example.com",
    "avatar": "",
    "created_at": "2024-01-01T00:00:00Z"
  }
}
```

### 3.2 用户登录
**接口地址**：`POST /api/user/login`
**请求参数**：
| 字段名 | 类型 | 必填 | 说明 |
|--------|------|------|------|
| account | string | 是 | 用户名或邮箱 |
| password | string | 是 | 密码 |

**返回示例**：
```json
{
  "code": 200,
  "msg": "登录成功",
  "data": {
    "access_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "refresh_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "user": {
      "id": 1,
      "username": "testuser",
      "email": "test@example.com",
      "avatar": ""
    }
  }
}
```

### 3.3 退出登录
**接口地址**：`POST /api/user/logout`
**请求头**：`Authorization: Bearer {access_token}`
**返回示例**：
```json
{
  "code": 200,
  "msg": "退出登录成功"
}
```

### 3.4 获取当前用户信息
**接口地址**：`GET /api/user/me`
**请求头**：`Authorization: Bearer {access_token}`
**返回示例**：
```json
{
  "code": 200,
  "msg": "获取用户信息成功",
  "data": {
    "id": 1,
    "username": "testuser",
    "email": "test@example.com",
    "avatar": "",
    "bio": "",
    "is_verified": false,
    "created_at": "2024-01-01T00:00:00Z"
  }
}
```

### 3.5 发送邮箱验证码
**接口地址**：`POST /api/user/send-verify-code`
**请求参数**：
| 字段名 | 类型 | 必填 | 说明 |
|--------|------|------|------|
| email | string | 是 | 邮箱地址 |

**返回示例**：
```json
{
  "code": 200,
  "msg": "验证码发送成功",
  "data": {
    "expires_in": 300
  }
}
```

### 3.6 验证邮箱
**接口地址**：`POST /api/user/verify-email`
**请求头**：`Authorization: Bearer {access_token}`
**请求参数**：
| 字段名 | 类型 | 必填 | 说明 |
|--------|------|------|------|
| email | string | 是 | 邮箱地址 |
| code | string | 是 | 6位验证码 |

### 3.7 刷新令牌
**接口地址**：`POST /api/user/refresh-token`
**请求参数**：
| 字段名 | 类型 | 必填 | 说明 |
|--------|------|------|------|
| refresh_token | string | 是 | 刷新令牌 |

## 4. 安全机制

### 4.1 JWT认证
- 所有需要登录的接口都需要在请求头携带`Authorization: Bearer {access_token}`
- AccessToken有效期24小时，RefreshToken有效期7天
- 令牌使用HS256算法签名，密钥通过环境变量配置

### 4.2 令牌黑名单
- 用户退出登录后，令牌会被加入Redis黑名单，有效期和令牌本身过期时间一致
- 认证中间件会优先检查令牌是否在黑名单中，黑名单中的令牌会被拒绝访问
- 自动过期机制避免黑名单无限膨胀

### 4.3 密码安全
- 用户密码使用bcrypt算法加密存储，不可逆
- 密码长度要求最少6位
- 修改密码需要验证旧密码

### 4.4 邮箱验证
- 验证码使用Redis存储，有效期5分钟
- 每个邮箱请求验证码有频率限制
- 验证码发送使用SMTP服务，支持主流邮箱服务商（QQ、163、Gmail等）

## 5. 单元测试
用户模块单元测试覆盖率达到85%以上，测试文件位于`src/backend/controllers/tests/user_controller_test.go`
运行测试命令：
```bash
cd src/backend
go test ./controllers/tests -v
```
