# GuyHub仓库模块设计文档
## 一、功能需求
### 核心功能
1. **仓库管理**
   - 支持创建公开/私有仓库
   - 支持修改仓库基本信息（名称、描述、公开状态）
   - 支持删除仓库
   - 支持获取个人仓库列表
   - 支持获取公开仓库列表
   - 支持查看仓库详情
2. **权限控制**
   - 仓库所有者拥有全部权限
   - 支持添加/移除仓库成员
   - 成员权限分级：所有者、管理员、开发者、访客
3. **仓库统计**
   - 仓库星标数统计
   - 仓库Fork数统计
   - 提交数统计
## 二、数据库设计
### repository表
| 字段名 | 类型 | 说明 |
| --- | --- | --- |
| id | bigint | 主键 |
| user_id | bigint | 所属用户ID |
| name | varchar(100) | 仓库名称，用户下唯一 |
| description | text | 仓库描述 |
| is_public | boolean | 是否公开，默认true |
| star_count | int | 星标数，默认0 |
| fork_count | int | Fork数，默认0 |
| created_at | timestamp | 创建时间 |
| updated_at | timestamp | 更新时间 |
| deleted_at | timestamp | 删除时间（软删除） |
### repository_member表
| 字段名 | 类型 | 说明 |
| --- | --- | --- |
| id | bigint | 主键 |
| repository_id | bigint | 仓库ID |
| user_id | bigint | 用户ID |
| role | varchar(20) | 角色：owner/admin/developer/guest |
| created_at | timestamp | 创建时间 |
| updated_at | timestamp | 更新时间 |
## 三、接口设计
### 1. 创建仓库
- 路径：POST /api/v1/repos
- 权限：登录用户
- 请求参数：
```json
{
  "name": "仓库名称",
  "description": "仓库描述",
  "is_public": true
}
```
- 响应：仓库详情
### 2. 获取个人仓库列表
- 路径：GET /api/v1/user/repos
- 权限：登录用户
- 响应：仓库列表
### 3. 获取公开仓库列表
- 路径：GET /api/v1/repos/public
- 权限：公开
- 响应：公开仓库列表
### 4. 获取仓库详情
- 路径：GET /api/v1/repos/:username/:repo_name
- 权限：公开（私有仓库需要成员权限）
- 响应：仓库详情
### 5. 修改仓库信息
- 路径：PUT /api/v1/repos/:username/:repo_name
- 权限：仓库所有者/管理员
- 请求参数：修改的字段
### 6. 删除仓库
- 路径：DELETE /api/v1/repos/:username/:repo_name
- 权限：仓库所有者
### 7. 星标仓库
- 路径：POST /api/v1/repos/:username/:repo_name/star
- 权限：登录用户
### 8. 取消星标
- 路径：DELETE /api/v1/repos/:username/:repo_name/star
- 权限：登录用户
### 9. Fork仓库
- 路径：POST /api/v1/repos/:username/:repo_name/fork
- 权限：登录用户