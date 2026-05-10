# GuyHub 后端用户模块

## 功能特性
- ✅ 用户表数据库模型设计（GORM）
- ✅ bcrypt密码加密存储
- ✅ JWT认证机制（访问令牌+刷新令牌）
- ✅ 4个核心接口：注册、登录、令牌刷新、退出登录
- ✅ 参数校验、错误处理、状态码规范

## 目录结构
```
backend/
├── main.go                 # 主入口文件
├── go.mod / go.sum         # 依赖配置
├── .env.example            # 环境变量示例
├── models/
│   └── user.go             # 用户模型定义
├── controllers/
│   └── user_controller.go  # 用户接口控制器
├── middlewares/
│   └── auth.go             # JWT认证中间件
├── utils/
│   └── jwt.go              # JWT工具类
└── migrations/
    └── migrate.go          # 数据库迁移脚本
```

## 快速开始
### 1. 配置环境变量
复制`.env.example`为`.env`，修改配置：
```bash
cp .env.example .env
```
编辑`.env`中的数据库、Redis、JWT等配置。

### 2. 执行数据库迁移
```bash
cd migrations
go run migrate.go
```
会自动创建`users`用户表。

### 3. 启动服务
```bash
go run main.go
```
服务默认运行在`http://localhost:8080`

## API接口文档
### 1. 用户注册
- **接口**: POST /api/v1/user/register
- **请求体**:
```json
{
  "username": "testuser",
  "email": "test@example.com",
  "password": "123456",
  "avatar": "https://example.com/avatar.jpg"
}
```

### 2. 用户登录
- **接口**: POST /api/v1/user/login
- **请求体**:
```json
{
  "account": "testuser 或 test@example.com",
  "password": "123456"
}
```
- **返回**: access_token（有效期1天）、refresh_token（有效期7天）

### 3. 刷新令牌
- **接口**: POST /api/v1/user/refresh-token
- **请求体**:
```json
{
  "refresh_token": "你的刷新令牌"
}
```
- **返回**: 新的access_token和refresh_token

### 4. 退出登录
- **接口**: POST /api/v1/user/logout
- **请求头**: Authorization: Bearer <access_token>
- **说明**: 可扩展加入Redis令牌黑名单实现真正失效

## 用户表字段
| 字段名         | 类型         | 说明                     |
|----------------|--------------|--------------------------|
| id             | uint         | 主键ID                   |
| username       | varchar(50)  | 用户名，唯一             |
| email          | varchar(100) | 邮箱，唯一               |
| password_hash  | varchar(255) | bcrypt加密后的密码哈希   |
| avatar         | varchar(255) | 头像URL                  |
| status         | int          | 状态：1正常 2禁用 3删除 |
| last_login_at  | timestamp    | 最后登录时间             |
| created_at     | timestamp    | 创建时间                 |
| updated_at     | timestamp    | 更新时间                 |
| deleted_at     | timestamp    | 删除时间（软删除）       |
