# Quick Start Guide

## Prerequisites Check
✅ MySQL running on localhost:3306  
✅ Redis running on localhost:6379  
✅ Database `mbg_inventory  created`  

## Steps to Run

### 1. Install Dependencies
```bash
cd /Users/faizalnurrozi/Documents/RESEARCH/Golang/mbg-project
go mod download
```

### 2. Verify Database Connection
```bash
mysql -u root -h localhost -e "SHOW DATABASES LIKE 'mbg_inventory';"
```

Should show:
```
+------------------------+
| Database (mbg_inventory)|
+------------------------+
| mbg_inventory          |
+------------------------+
```

### 3. Run Migrations
```bash
# Apply database schema
go run cmd/rest-api/main.go
```

The application will auto-migrate tables on first run.

### 4. Start the Server
```bash
make run
# Or directly:
go run cmd/rest-api/main.go
```

### 5. Test the API

**Health Check:**
```bash
curl http://localhost:8080/health
```

Expected response:
```json
{
  "status": "healthy",
  "service": "MBG Inventory API",
  "time": "2026-01-27T23:30:00+07:00"
}
```

**Register a User:**
```bash
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "username": "admin",
    "email": "admin@mbg.com",
    "password": "admin123456"
  }'
```

**Login:**
```bash
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "username": "admin",
    "password": "admin123456"
  }'
```

Save the `access_token` from the response.

**Get Current User:**
```bash
curl http://localhost:8080/api/v1/users/me \
  -H "Authorization: Bearer YOUR_ACCESS_TOKEN_HERE"
```

**Create a Branch:**
```bash
curl -X POST http://localhost:8080/api/v1/branches \
  -H "Authorization: Bearer YOUR_ACCESS_TOKEN_HERE" \
  -H "Content-Type: application/json" \
  -d '{
    "code": "HQ-01",
    "name": "Head Office",
    "address": "Jakarta, Indonesia",
    "phone": "+62211234567"
  }'
```

## Troubleshooting

### MySQL Connection Failed
```bash
# Check MySQL is running
mysql -u root -h localhost -e "SELECT 1;"

# Check database exists
mysql -u root -h localhost -e "SHOW DATABASES;"
```

### Redis Connection Failed
```bash
# Check Redis is running
redis-cli ping
```

Should return: `PONG`

### Port Already in Use
If port 8080 is already in use, update `.env`:
```
APP_PORT=8081
```

## Available Endpoints

### Authentication
- POST `/api/v1/auth/register` - Register
- POST `/api/v1/auth/login` - Login  
- POST `/api/v1/auth/refresh` - Refresh token

### Users (Protected)
- GET `/api/v1/users/me` - Current user
- PUT `/api/v1/users/me` - Update profile
- PUT `/api/v1/users/me/password` - Change password
- GET `/api/v1/users` - List users (Admin)
- POST `/api/v1/users` - Create user (Admin)

### Branches (Protected)
- GET `/api/v1/branches` - List branches
- POST `/api/v1/branches` - Create branch
- GET `/api/v1/branches/:id` - Get branch
- PUT `/api/v1/branches/:id` - Update branch
- DELETE `/api/v1/branches/:id` - Delete branch
- GET `/api/v1/branches/hierarchy/tree` - Get hierarchy

## Next Steps

After successfully running:
1. Create a few branches to test hierarchy
2. Explore the API with Postman or similar tool
3. Check the database tables in MySQL
4. Review logs in the console

For complete API documentation, see `docs/REST_API.md`
