# REST API Documentation

## Base URL
```
http://localhost:8080
```

## Architecture

The system provides **dual interfaces**:
- **REST API** (HTTP/JSON) - For web/mobile clients via Fiber
- **gRPC** - For internal service-to-service communication

Both interfaces share the same business logic and authentication system.

---

## Authentication

Most endpoints require a JWT token in the Authorization header:

```http
Authorization: Bearer <access_token>
```

### Token Lifespan
- **Access Token**: 15 minutes (configurable)
- **Refresh Token**: 7 days (configurable)

---

## Public Endpoints (No Auth Required)

### POST /api/v1/auth/register
Register a new user account.

**Request:**
```json
{
  "username": "john_doe",
  "email": "john@example.com",
  "password": "securepassword123",
  "branch_id": "branch-uuid"  // optional
}
```

**Response:** `201 Created`
```json
{
  "success": true,
  "message": "User registered successfully",
  "data": {
    "id": "user-uuid",
    "username": "john_doe",
    "email": "john@example.com",
    "role": "user",
    "branch_id": "branch-uuid",
    "is_active": true,
    "created_at": "2026-01-27T10:00:00+07:00",
    "updated_at": "2026-01-27T10:00:00+07:00"
  },
  "timestamp": "2026-01-27T10:00:00+07:00"
}
```

**Errors:**
- `409` - Username or email already exists
- `400` - Invalid input (weak password, invalid email)

---

### POST /api/v1/auth/login
Authenticate and receive tokens.

**Request:**
```json
{
  "username": "john_doe",
  "password": "securepassword123"
}
```

**Response:** `200 OK`
```json
{
  "success": true,
  "message": "Login successful",
  "data": {
    "tokens": {
      "access_token": "eyJhbGciOiJIUzI1NiIs...",
      "refresh_token": "eyJhbGciOiJIUzI1NiIs...",
      "expires_in": 900
    },
    "user": {
      "id": "user-uuid",
      "username": "john_doe",
      "email": "john@example.com",
      "role": "user",
      "is_active": true
    }
  },
  "timestamp": "2026-01-27T10:00:00+07:00"
}
```

**Errors:**
- `401` - Invalid credentials
- `403` - User account is inactive

---

### POST /api/v1/auth/refresh
Get new access token using refresh token.

**Request:**
```json
{
  "refresh_token": "eyJhbGciOiJIUzI1NiIs..."
}
```

**Response:** `200 OK`
```json
{
  "success": true,
  "message": "Token refreshed successfully",
  "data": {
    "access_token": "eyJhbGciOiJIUzI1NiIs...",
    "refresh_token": "eyJhbGciOiJIUzI1NiIs...",
    "expires_in": 900
  },
  "timestamp": "2026-01-27T10:00:00+07:00"
}
```

**Errors:**
- `401` - Invalid or expired refresh token

---

## Protected Endpoints (Auth Required)

### POST /api/v1/users/logout
Invalidate all user refresh tokens.

**Headers:**
```http
Authorization: Bearer <access_token>
```

**Response:** `200 OK`
```json
{
  "success": true,
  "message": "Logout successful",
  "data": null,
  "timestamp": "2026-01-27T10:00:00+07:00"
}
```

---

### GET /api/v1/users/me
Get current user profile.

**Headers:**
```http
Authorization: Bearer <access_token>
```

**Response:** `200 OK`
```json
{
  "success": true,
  "message": "User retrieved successfully",
  "data": {
    "id": "user-uuid",
    "username": "john_doe",
    "email": "john@example.com",
    "role": "user",
    "branch_id": "branch-uuid",
    "is_active": true,
    "created_at": "2026-01-27T10:00:00+07:00",
    "updated_at": "2026-01-27T10:00:00+07:00"
  }
}
```

---

### PUT /api/v1/users/me
Update current user profile.

**Headers:**
```http
Authorization: Bearer <access_token>
```

**Request:**
```json
{
  "username": "new_username",  // optional
  "email": "newemail@example.com"  // optional
}
```

**Note:** Users cannot change their own role.

**Response:** `200 OK`
```json
{
  "success": true,
  "message": "User updated successfully",
  "data": { /* updated user object */ }
}
```

---

### PUT /api/v1/users/me/password
Change password.

**Headers:**
```http
Authorization: Bearer <access_token>
```

**Request:**
```json
{
  "old_password": "currentpassword",
  "new_password": "newsecurepassword123"
}
```

**Response:** `200 OK`
```json
{
  "success": true,
  "message": "Password changed successfully",
  "data": null
}
```

**Note:** All refresh tokens are invalidated after password change for security.

**Errors:**
- `401` - Incorrect old password
- `400` - New password too weak

---

## Admin Endpoints (Requires Admin Role)

### GET /api/v1/users
List all users with optional filters.

**Headers:**
```http
Authorization: Bearer <access_token>
```

**Query Parameters:**
- `role` (optional) - Filter by role
- `branch_id` (optional) - Filter by branch
- `is_active` (optional) - Filter by status (true/false)
- `search` (optional) - Search in username/email
- `page` (optional, default: 1) - Page number
- `page_size` (optional, default: 10) - Items per page

**Example:**
```
GET /api/v1/users?role=staff&page=1&page_size=20
```

**Response:** `200 OK`
```json
{
  "success": true,
  "message": "Users retrieved successfully",
  "data": [
    {
      "id": "user-uuid-1",
      "username": "user1",
      "email": "user1@example.com",
      "role": "staff"
    },
    // ... more users
  ],
  "pagination": {
    "page": 1,
    "page_size": 20,
    "total_items": 45,
    "total_pages": 3
  },
  "timestamp": "2026-01-27T10:00:00+07:00"
}
```

---

### GET /api/v1/users/:id
Get user by ID.

**Headers:**
```http
Authorization: Bearer <access_token>
```

**Response:** `200 OK`
```json
{
  "success": true,
  "message": "User retrieved successfully",
  "data": {
    "id": "user-uuid",
    "username": "john_doe",
    "email": "john@example.com",
    "role": "staff",
    "branch_id": "branch-uuid",
    "is_active": true
  }
}
```

**Errors:**
- `404` - User not found

---

### POST /api/v1/users
Create a new user.

**Headers:**
```http
Authorization: Bearer <access_token>
```

**Request:**
```json
{
  "username": "new_user",
  "email": "newuser@example.com",
  "password": "securepassword123",
  "role": "staff",
  "branch_id": "branch-uuid"  // optional
}
```

**Available Roles:**
- `admin` - Full system access
- `manager` - Branch management
- `supervisor` - Operational oversight
- `staff` - Daily operations
- `user` - Basic access

**Response:** `201 Created`
```json
{
  "success": true,
  "message": "User created successfully",
  "data": { /* user object */ }
}
```

**Errors:**
- `409` - Username or email already exists
- `400` - Invalid role or input

---

### PUT /api/v1/users/:id
Update user information.

**Headers:**
```http
Authorization: Bearer <access_token>
```

**Request:**
```json
{
  "username": "updated_user",  // optional
  "email": "updated@example.com",  // optional
  "role": "manager",  // optional
  "branch_id": "new-branch-uuid",  // optional
  "is_active": true  // optional
}
```

**Response:** `200 OK`
```json
{
  "success": true,
  "message": "User updated successfully",
  "data": { /* updated user object */ }
}
```

---

### DELETE /api/v1/users/:id
Delete a user.

**Headers:**
```http
Authorization: Bearer <access_token>
```

**Response:** `200 OK`
```json
{
  "success": true,
  "message": "User deleted successfully",
  "data": null
}
```

**Errors:**
- `404` - User not found

---

---

## Branch Management

### POST /api/v1/branches
Create a new branch. (Admin only)

**Request:**
```json
{
  "name": "Central Warehouse",
  "code": "CWH-001",
  "address": "123 Main St",
  "parent_branch_id": null
}
```

### GET /api/v1/branches
List all branches.

---

## Inventory Management

### POST /api/v1/inventory/categories
Create a new product category.

### POST /api/v1/inventory/items
Create a new inventory item.

### GET /api/v1/inventory/items
List items with search and category filtering.

### POST /api/v1/inventory/move
Record stock movement.
**Types:** `IN`, `OUT`, `TRANSFER`, `ADJUSTMENT`.

**Request:**
```json
{
  "item_id": "item-uuid",
  "source_branch_id": "branch-uuid", // for OUT/TRANSFER
  "dest_branch_id": "branch-uuid",   // for IN/TRANSFER/ADJUSTMENT
  "type": "TRANSFER",
  "quantity": 10,
  "notes": "Moving stock to branch A"
}
```

---

## Source Management (Procurement)

### POST /api/v1/source/suppliers
Register a new supplier.

### POST /api/v1/source/procurements
Create a purchase order.

### PUT /api/v1/source/procurements/:id/receive
Receive items from an order. **Automatically adds stock to inventory.**

---

## Distribution (to Schools)

### POST /api/v1/distribution/schools
Register a destination school.

### POST /api/v1/distribution/orders
Create a distribution shipment.

### PUT /api/v1/distribution/orders/:id/ship
Mark shipment as SHIPPED. **Automatically deducts stock from source branch.**

---

---

## Employee Management

### POST /api/v1/employees
Register a new employee record. (Admin/Manager only)

**Request:**
```json
{
  "name": "Jane Smith",
  "position": "WAREHOUSE",
  "branch_id": "branch-uuid",
  "user_id": "user-uuid", // optional link to system account
  "phone": "08123456789",
  "email": "jane@mbg.com",
  "address": "456 Side St"
}
```

### GET /api/v1/employees
List employees with branch and position filtering.

---

---

## Schedule Management

### POST /api/v1/schedules/shifts
Create a new employee work shift.

### GET /api/v1/schedules/shifts
List shifts with employee and branch filtering.

### POST /api/v1/schedules/distributions
Schedule a delivery to a school.

### PATCH /api/v1/schedules/distributions/:id/status
Update the status of a distribution plan.

---

---

## Accounting & Financial Reports

### POST /api/v1/accounting/accounts
Create a new account in the Chart of Accounts.

### GET /api/v1/accounting/accounts
List all accounts with type filtering.

### POST /api/v1/accounting/journal-entries
Record a new financial transaction (Journal Entry).
**Requirements:** Total Debits must equal Total Credits.

### PUT /api/v1/accounting/journal-entries/:id/post
Post a draft journal entry to the ledger.

### GET /api/v1/accounting/reports/balance-sheet
Generate a Point-in-Time balance sheet.

---

## Health Check

### GET /health
Check if the API is running.

**Response:** `200 OK`
```json
{
  "status": "healthy",
  "service": "MBG Inventory API",
  "time": "2026-01-27T10:00:00+07:00"
}
```

---

## Error Responses

All errors follow this format:

```json
{
  "success": false,
  "error": {
    "code": "ERROR_CODE",
    "message": "Human-readable error message",
    "details": {
      // Optional additional context
    }
  },
  "timestamp": "2026-01-27T10:00:00+07:00"
}
```

### Error Codes

| HTTP Status | Code | Description |
|-------------|------|-------------|
| 400 | VALIDATION_ERROR | Invalid input data |
| 401 | UNAUTHORIZED | Missing or invalid authentication |
| 403 | FORBIDDEN | Insufficient permissions |
| 404 | NOT_FOUND | Resource not found |
| 409 | CONFLICT | Resource already exists |
| 500 | INTERNAL_ERROR | Internal server error |

---

## Example Usage with cURL

### Register
```bash
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "username": "testuser",
    "email": "test@example.com",
    "password": "password123"
  }'
```

### Login
```bash
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "username": "testuser",
    "password": "password123"
  }'
```

### Get Current User
```bash
curl -X GET http://localhost:8080/api/v1/users/me \
  -H "Authorization: Bearer <access_token>"
```

### List Users (Admin)
```bash
curl -X GET "http://localhost:8080/api/v1/users?page=1&page_size=10" \
  -H "Authorization: Bearer <access_token>"
```

---

## Rate Limiting

⚠️ Rate limiting will be implemented in future versions.

---

## CORS

CORS is enabled for all origins in development. Configure appropriately for production.

---

## Next Steps

Future API additions:
- File upload for reports
- WebSocket for real-time updates
