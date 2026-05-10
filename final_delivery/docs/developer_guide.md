# GuyHub 开发者文档
## 本地部署指南
### 环境要求
- Go 1.20+
- Node.js 16+
- PostgreSQL 13+
- Redis 6+
### 后端部署
1. 克隆仓库到本地：`git clone https://github.com/guyhub/guyhub.git`
2. 进入后端目录：`cd guyhub/src/backend`
3. 复制配置文件：`cp config.example.yaml config.yaml`
4. 修改配置文件中的数据库、Redis连接信息
5. 安装依赖：`go mod download`
6. 运行数据库迁移：`go run main.go migrate`
7. 启动后端服务：`go run main.go server`
后端服务默认运行在 http://localhost:8080
### 前端部署
1. 进入前端目录：`cd guyhub/src/frontend`
2. 安装依赖：`npm install`
3. 复制环境变量文件：`cp .env.example .env`
4. 修改环境变量中的后端API地址
5. 启动前端开发服务器：`npm run dev`
前端服务默认运行在 http://localhost:5173
## 接口文档
### 接口地址
所有接口的Base URL为：`http://your-domain/api`
### 认证方式
接口采用JWT认证，需要在请求头中携带：`Authorization: Bearer <token>`
登录和注册接口不需要认证。
### 接口列表
#### 用户模块
- `POST /user/register` 用户注册
- `POST /user/login` 用户登录
- `GET /user/me` 获取当前用户信息
- `POST /user/refresh_token` 刷新令牌
- `POST /user/logout` 退出登录
- `PUT /user/update` 更新用户信息
#### 仓库模块
- `POST /repo/create` 创建仓库
- `GET /repo/list` 获取用户仓库列表
- `GET /repo/:id` 获取仓库详情
- `PUT /repo/:id` 更新仓库信息
- `DELETE /repo/:id` 删除仓库
- `POST /repo/:id/star` Star仓库
- `POST /repo/:id/unstar` 取消Star仓库
- `POST /repo/:id/fork` Fork仓库
完整的接口文档可以访问后端服务的 `/swagger/index.html` 页面查看。
## 贡献指南
### 代码规范
- Go代码遵循官方Go代码规范，使用`gofmt`格式化代码
- 前端代码遵循ESLint规范，使用`prettier`格式化代码
### 提交规范
- 提交信息采用Angular提交规范：`<type>(<scope>): <subject>`
- type可选值：feat(新功能)、fix(修复Bug)、docs(文档修改)、style(代码格式修改)、refactor(重构)、test(测试相关)、chore(构建/工具相关)
### 提交流程
1. Fork本仓库到您的账号下
2. 创建新的功能分支：`git checkout -b feature/your-feature`
3. 提交您的修改：`git commit -m 'feat: add some feature'`
4. 推送到您的分支：`git push origin feature/your-feature`
5. 提交Pull Request到本仓库的main分支
## 开发环境搭建教程
### 开发工具推荐
- Go开发：GoLand、VS Code + Go插件
- 前端开发：VS Code + Volar插件
- 数据库工具：DBeaver、Navicat
### 调试配置
- 后端调试：在GoLand中配置运行main.go，参数为server
- 前端调试：在VS Code中配置Chrome调试，指向http://localhost:5173