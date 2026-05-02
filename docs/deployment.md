# GuyHub项目部署文档
## 一、环境要求
### 服务器环境
- 操作系统：Linux/macOS
- Docker >= 20.10.0
- Docker Compose >= 2.0.0
- Go >= 1.21.0（开发环境）
- Node.js >= 18.0.0（开发环境）

### 依赖服务
- PostgreSQL >= 15.0
- Redis >= 7.0

## 二、快速部署（Docker Compose）
### 1. 克隆项目
```bash
git clone <仓库地址>
cd GuyHub
```

### 2. 配置环境变量
```bash
# 复制后端环境变量模板
cp src/backend/.env.example src/backend/.env

# 复制前端环境变量模板
cp src/frontend/.env.example src/frontend/.env

# 根据实际情况修改配置文件
```

#### 后端环境变量说明
| 变量名 | 说明 | 默认值 |
| --- | --- | --- |
| SERVER_PORT | 后端服务端口 | 8080 |
| DB_HOST | PostgreSQL地址 | postgres |
| DB_PORT | PostgreSQL端口 | 5432 |
| DB_USER | PostgreSQL用户名 | guyhub |
| DB_PASSWORD | PostgreSQL密码 | guyhub123 |
| DB_NAME | PostgreSQL数据库名 | guyhub |
| REDIS_HOST | Redis地址 | redis |
| REDIS_PORT | Redis端口 | 6379 |
| REDIS_PASSWORD | Redis密码 | 无 |
| REDIS_DB | Redis数据库 | 0 |
| JWT_SECRET | JWT签名密钥 | 随机生成 |
| JWT_EXPIRE_HOURS | JWT过期时间（小时） | 24 |
| EMAIL_SMTP_HOST | 邮箱SMTP地址 | smtp.163.com |
| EMAIL_SMTP_PORT | 邮箱SMTP端口 | 465 |
| EMAIL_USER | 邮箱账号 |  |
| EMAIL_PASSWORD | 邮箱授权码 |  |

### 3. 启动服务
```bash
# 启动所有服务（PostgreSQL、Redis、后端、前端）
docker compose up -d
```

### 4. 验证部署
- 后端服务：访问 http://localhost:8080/health
- 前端服务：访问 http://localhost:3000
- 数据库：检查容器是否正常运行 `docker compose ps postgres`
- Redis：检查容器是否正常运行 `docker compose ps redis`

## 三、生产环境部署
### 1. 配置优化
- PostgreSQL：开启数据持久化，配置备份策略
- Redis：开启持久化，配置密码
- 后端：配置HTTPS，开启Gzip压缩
- 前端：打包为静态文件，使用Nginx部署
- 配置反向代理（Nginx），统一端口入口

### 2. 数据库备份
```bash
# 备份PostgreSQL
docker exec guyhub-postgres pg_dump -U guyhub guyhub > backup.sql

# 恢复PostgreSQL
docker exec -i guyhub-postgres psql -U guyhub guyhub < backup.sql
```

### 3. 监控与日志
- 使用docker logs查看服务日志：`docker logs -f guyhub-backend`
- 配置Prometheus + Grafana监控系统资源
- 配置错误告警（邮件/企业微信等）

## 四、常见问题
### 1. 端口冲突
如果端口被占用，可以修改docker-compose.yml中的端口映射：
```yaml
services:
  backend:
    ports:
      - "8081:8080" # 修改为其他端口
  frontend:
    ports:
      - "3001:3000" # 修改为其他端口
```

### 2. 数据库连接失败
- 检查数据库容器是否正常启动：`docker compose ps postgres`
- 检查环境变量中的数据库配置是否正确
- 查看后端日志排查具体错误：`docker logs guyhub-backend`

### 3. Redis连接失败
- 检查Redis容器是否正常启动：`docker compose ps redis`
- 检查环境变量中的Redis配置是否正确
- 确认Redis是否配置了密码，配置文件中是否对应填写