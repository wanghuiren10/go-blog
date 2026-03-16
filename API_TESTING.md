# API Testing Guide

Quick guide to test the blog system API using curl or any HTTP client.

## Setup

1. Make sure MySQL is running and create the database:
```sql
CREATE DATABASE qoder_blog CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
```

2. Update `.env` file with your MySQL credentials (or copy from `.env.example`):
```bash
cp .env.example .env
```

3. Run the server:
```bash
go run main.go
```

Server will start at: http://localhost:8080

## Testing Workflow

### 1. Health Check
```bash
curl http://localhost:8080/health
```

### 2. Register a New User
```bash
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d "{\"username\":\"testuser\",\"email\":\"test@example.com\",\"password\":\"password123\",\"nickname\":\"Test User\"}"
```

### 3. Login
```bash
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d "{\"username\":\"testuser\",\"password\":\"password123\"}"
```

Save the token from response for next requests.

### 4. Get User Profile (with token)
```bash
curl http://localhost:8080/api/v1/profile \
  -H "Authorization: Bearer YOUR_TOKEN_HERE"
```

### 5. Create an Article (with token)
```bash
curl -X POST http://localhost:8080/api/v1/articles \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_TOKEN_HERE" \
  -d "{\"title\":\"My First Blog Post\",\"content\":\"This is the content of my first blog post. It can be very long.\",\"summary\":\"A brief summary\",\"status\":\"published\"}"
```

### 6. List All Articles (public)
```bash
curl "http://localhost:8080/api/v1/articles?page=1&page_size=10"
```

### 7. Get Article by ID (public)
```bash
curl http://localhost:8080/api/v1/articles/1
```

### 8. Update Article (with token)
```bash
curl -X PUT http://localhost:8080/api/v1/articles/1 \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_TOKEN_HERE" \
  -d "{\"title\":\"Updated Title\",\"content\":\"Updated content here\"}"
```

### 9. Get My Articles (with token)
```bash
curl http://localhost:8080/api/v1/my-articles \
  -H "Authorization: Bearer YOUR_TOKEN_HERE"
```

### 10. Delete Article (with token)
```bash
curl -X DELETE http://localhost:8080/api/v1/articles/1 \
  -H "Authorization: Bearer YOUR_TOKEN_HERE"
```

## PowerShell Examples

For Windows PowerShell users:

### Register User
```powershell
$body = @{
    username = "testuser"
    email = "test@example.com"
    password = "password123"
    nickname = "Test User"
} | ConvertTo-Json

Invoke-RestMethod -Uri "http://localhost:8080/api/v1/auth/register" -Method Post -Body $body -ContentType "application/json"
```

### Login
```powershell
$body = @{
    username = "testuser"
    password = "password123"
} | ConvertTo-Json

$response = Invoke-RestMethod -Uri "http://localhost:8080/api/v1/auth/login" -Method Post -Body $body -ContentType "application/json"
$token = $response.data.token
Write-Host "Token: $token"
```

### Create Article
```powershell
$headers = @{
    Authorization = "Bearer $token"
}

$body = @{
    title = "My First Blog Post"
    content = "This is the content of my first blog post."
    summary = "A brief summary"
    status = "published"
} | ConvertTo-Json

Invoke-RestMethod -Uri "http://localhost:8080/api/v1/articles" -Method Post -Headers $headers -Body $body -ContentType "application/json"
```

### Get Articles
```powershell
Invoke-RestMethod -Uri "http://localhost:8080/api/v1/articles?page=1&page_size=10"
```

## Using Postman

1. Import the following as a Postman Collection
2. Set environment variable `base_url` = `http://localhost:8080`
3. Set environment variable `token` = your JWT token after login

## Common Response Codes

- `200` - Success
- `400` - Bad Request (validation error)
- `401` - Unauthorized (missing or invalid token)
- `404` - Not Found
- `500` - Internal Server Error

## Notes

- JWT tokens expire after 7 days (configurable in `.env`)
- Article status can be: `draft` or `published`
- Only article authors can update/delete their own articles
- Public endpoints don't require authentication
- Protected endpoints require Bearer token in Authorization header
