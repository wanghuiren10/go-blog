# Qoder Blog System

基于 Go 语言的 RESTful 博客 API 系统，采用 Gin 框架、GORM 和 MySQL，**遵循 Go 最佳实践的分层架构**。

## 功能特性

- ✅ 用户认证（JWT 注册/登录）
- ✅ 文章管理（CRUD 操作）
- ✅ RESTful API 设计
- ✅ **分层架构**（Handler → Service → Repository）
- ✅ **依赖注入**
- ✅ **接口驱动设计**
- ✅ MySQL 数据库 + GORM ORM
- ✅ bcrypt 密码加密
- ✅ JWT 令牌认证
- ✅ CORS 跨域支持

## 技术栈

- **语言**: Go 1.21+
- **Web框架**: Gin
- **ORM**: GORM
- **数据库**: MySQL 8.0+
- **认证**: JWT (JSON Web Token)
- **密码加密**: bcrypt
- **架构**: Clean Architecture（整洁架构）

## 项目结构

```
qoder-blog/
├── cmd/                          # 应用入口
│   └── api/
│       └── main.go              # 主程序（依赖注入）
│
├── internal/                     # 私有业务代码
│   ├── domain/                  # 领域模型层
│   │   ├── user.go             # 用户实体
│   │   └── article.go          # 文章实体
│   │
│   ├── dto/                     # 数据传输对象
│   │   ├── auth_dto.go         # 认证请求/响应
│   │   └── article_dto.go      # 文章请求/响应
│   │
│   ├── repository/              # 数据访问层
│   │   ├── user_repository.go  # 用户数据访问
│   │   └── article_repository.go # 文章数据访问
│   │
│   ├── service/                 # 业务逻辑层
│   │   ├── auth_service.go     # 认证业务逻辑
│   │   └── article_service.go  # 文章业务逻辑
│   │
│   ├── handler/                 # HTTP处理层
│   │   ├── auth_handler.go     # 认证HTTP处理
│   │   └── article_handler.go  # 文章HTTP处理
│   │
│   ├── middleware/              # 中间件
│   │   ├── auth.go             # JWT认证
│   │   └── cors.go             # CORS跨域
│   │
│   └── router/                  # 路由配置
│       └── router.go           # 路由注册
│
├── pkg/                         # 公共库
│   ├── config/                  # 配置管理
│   ├── database/                # 数据库连接
│   ├── jwt/                     # JWT工具
│   └── response/                # 响应工具
│
├── .env.example
├── go.mod
└── go.sum
```

## Prerequisites

- Go 1.21 or higher
- MySQL 8.0 or higher

## Installation

1. **Clone the repository** (or you're already in the project directory)

2. **Install dependencies**
```bash
go mod download
```

3. **Setup MySQL database**
```sql
CREATE DATABASE qoder_blog CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
```

4. **Configure environment variables**
```bash
cp .env.example .env
```

Edit `.env` file with your database credentials:
```env
DB_HOST=localhost
DB_PORT=3306
DB_USER=root
DB_PASSWORD=your_password
DB_NAME=qoder_blog
```

5. **运行应用**
```bash
go run ./cmd/api/main.go
```

服务器将在 `http://localhost:8080` 启动

## API Endpoints

### Authentication

#### Register User
```http
POST /api/v1/auth/register
Content-Type: application/json

{
  "username": "john",
  "email": "john@example.com",
  "password": "password123",
  "nickname": "John Doe"
}
```

#### Login
```http
POST /api/v1/auth/login
Content-Type: application/json

{
  "username": "john",
  "password": "password123"
}
```

Response:
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "user": {
      "id": 1,
      "username": "john",
      "email": "john@example.com",
      "nickname": "John Doe"
    }
  }
}
```

#### Get User Profile (Protected)
```http
GET /api/v1/profile
Authorization: Bearer <token>
```

### Articles

#### List Articles (Public)
```http
GET /api/v1/articles?page=1&page_size=10&status=published
```

#### Get Article by ID (Public)
```http
GET /api/v1/articles/:id
```

#### Create Article (Protected)
```http
POST /api/v1/articles
Authorization: Bearer <token>
Content-Type: application/json

{
  "title": "My First Article",
  "content": "This is the article content...",
  "summary": "Brief summary of the article",
  "cover": "https://example.com/cover.jpg",
  "status": "published"
}
```

#### Update Article (Protected)
```http
PUT /api/v1/articles/:id
Authorization: Bearer <token>
Content-Type: application/json

{
  "title": "Updated Title",
  "content": "Updated content...",
  "status": "published"
}
```

#### Delete Article (Protected)
```http
DELETE /api/v1/articles/:id
Authorization: Bearer <token>
```

#### Get My Articles (Protected)
```http
GET /api/v1/my-articles?page=1&page_size=10
Authorization: Bearer <token>
```

### Health Check
```http
GET /health
```

## Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| SERVER_PORT | Server port | 8080 |
| GIN_MODE | Gin mode (debug/release) | debug |
| DB_HOST | MySQL host | localhost |
| DB_PORT | MySQL port | 3306 |
| DB_USER | MySQL user | root |
| DB_PASSWORD | MySQL password | root |
| DB_NAME | Database name | qoder_blog |
| JWT_SECRET | JWT secret key | qoder-blog-secret-key-2026 |

## Database Schema

### Users Table
- id (primary key)
- username (unique)
- email (unique)
- password (hashed)
- nickname
- avatar
- created_at
- updated_at
- deleted_at

### Articles Table
- id (primary key)
- title
- content
- summary
- cover
- author_id (foreign key to users)
- view_count
- status (draft/published)
- created_at
- updated_at
- deleted_at

## 开发指南

### 编译
```bash
go build -o qoder-blog.exe ./cmd/api
```

### 运行测试
```bash
go test ./...
```

### 格式化代码
```bash
go fmt ./...
```

## 架构说明

本项目采用分层架构，符合 Go 最佳实践：

```
请求 → Handler → Service → Repository → 数据库
         ↓           ↓           ↓
       HTTP处理   业务逻辑     数据访问
```

### 各层职责

| 层级 | 职责 | 输入 | 输出 |
|------|------|------|------|
| Handler | HTTP请求处理 | `*gin.Context` | HTTP响应 |
| Service | 业务逻辑处理 | DTO | DTO |
| Repository | 数据库操作 | Domain实体 | Domain实体 |
| Domain | 领域模型定义 | - | - |

## Security Notes

- Passwords are hashed using bcrypt
- JWT tokens expire after 7 days
- Protected endpoints require valid JWT token in Authorization header
- CORS is enabled for all origins (configure for production)

## License

MIT License

## 作者

Qoder Team - 2026
