# API Documentation - User Service

## gRPC User Service

The User Service provides authentication and user management functionality.

### Base URL
```
localhost:50051
```

### Authentication

Most endpoints require authentication via JWT token in metadata:
```
authorization: Bearer <access_token>
```

Public endpoints (no auth required):
- `Register`
- `Login`
- `RefreshToken`

---

## Authentication Endpoints

### Register

Register a new user account.

**Method:** `user.UserService/Register`

**Request:**
```protobuf
{
  "username": "john_doe",
  "email": "john@example.com",
  "password": "securepassword123",
  "branch_id": "branch-uuid" // optional
}
```

**Response:**
```protobuf
{
  "user": {
    "id": "user-uuid",
    "username": "john_doe",
    "email": "john@example.com",
    "role": "user",
    "branch_id": "branch-uuid",
    "is_active": true,
    "created_at": "2026-01-27T10:00:00Z",
    "updated_at": "2026-01-27T10:00:00Z"
  },
  "message": "User registered successfully"
}
```

**Errors:**
- `ALREADY_EXISTS`: Username or email already exists
- `INVALID_ARGUMENT`: Invalid input (weak password, invalid email)

---

### Login

Authenticate user and receive tokens.

**Method:** `user.UserService/Login`

**Request:**
```protobuf
{
  "username": "john_doe",
  "password": "securepassword123"
}
```

**Response:**
```protobuf
{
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
  },
  "message": "Login successful"
}
```

**Errors:**
- `UNAUTHENTICATED`: Invalid credentials
- `PERMISSION_DENIED`: User account is inactive

---

### Refresh Token

Get new access token using refresh token.

**Method:** `user.UserService/RefreshToken`

**Request:**
```protobuf
{
  "refresh_token": "eyJhbGciOiJIUzI1NiIs..."
}
```

**Response:**
```protobuf
{
  "tokens": {
    "access_token": "eyJhbGciOiJIUzI1NiIs...",
    "refresh_token": "eyJhbGciOiJIUzI1NiIs...",
    "expires_in": 900
  },
  "message": "Token refreshed successfully"
}
```

**Errors:**
- `UNAUTHENTICATED`: Invalid or expired refresh token
- `PERMISSION_DENIED`: User account is inactive

---

### Logout

Invalidate user's refresh tokens.

**Method:** `user.UserService/Logout`

**Auth:** Required

**Request:**
```protobuf
{
  "user_id": "user-uuid"
}
```

**Response:**
```protobuf
{
  "message": "Logout successful"
}
```

---

## User Management Endpoints

### Get User

Retrieve user by ID.

**Method:** `user.UserService/GetUser`

**Auth:** Required

**Request:**
```protobuf
{
  "id": "user-uuid"
}
```

**Response:**
```protobuf
{
  "user": {
    "id": "user-uuid",
    "username": "john_doe",
    "email": "john@example.com",
    "role": "user",
    "branch_id": "branch-uuid",
    "is_active": true,
    "created_at": "2026-01-27T10:00:00Z",
    "updated_at": "2026-01-27T10:00:00Z"
  }
}
```

**Errors:**
- `NOT_FOUND`: User not found

---

### Create User

Create a new user (admin only).

**Method:** `user.UserService/CreateUser`

**Auth:** Required (Admin role)

**Request:**
```protobuf
{
  "username": "new_user",
  "email": "newuser@example.com",
  "password": "securepassword123",
  "role": "staff",
  "branch_id": "branch-uuid"
}
```

**Response:**
```protobuf
{
  "user": {
    "id": "user-uuid",
    "username": "new_user",
    "email": "newuser@example.com",
    "role": "staff",
    "branch_id": "branch-uuid",
    "is_active": true
  },
  "message": "User created successfully"
}
```

**Roles:**
- `admin` - Full system access
- `manager` - Branch management
- `supervisor` - Operational oversight
- `staff` - Daily operations
- `user` - Basic access

**Errors:**
- `PERMISSION_DENIED`: Not admin
- `ALREADY_EXISTS`: Username or email exists
- `INVALID_ARGUMENT`: Invalid role or input

---

### Update User

Update user information (admin only).

**Method:** `user.UserService/UpdateUser`

**Auth:** Required (Admin role)

**Request:**
```protobuf
{
  "id": "user-uuid",
  "username": "updated_user",  // optional
  "email": "updated@example.com",  // optional
  "role": "manager",  // optional
  "branch_id": "new-branch-uuid",  // optional
  "is_active": true  // optional
}
```

**Response:**
```protobuf
{
  "user": {
    "id": "user-uuid",
    "username": "updated_user",
    "email": "updated@example.com",
    "role": "manager"
  },
  "message": "User updated successfully"
}
```

---

### Delete User

Delete a user (admin only).

**Method:** `user.UserService/DeleteUser`

**Auth:** Required (Admin role)

**Request:**
```protobuf
{
  "id": "user-uuid"
}
```

**Response:**
```protobuf
{
  "message": "User deleted successfully"
}
```

---

### List Users

Get paginated list of users with filters.

**Method:** `user.UserService/ListUsers`

**Auth:** Required

**Request:**
```protobuf
{
  "role": "staff",  // optional filter
  "branch_id": "branch-uuid",  // optional filter
  "is_active": true,  // optional filter
  "search": "john",  // optional search in username/email
  "page": 1,
  "page_size": 10
}
```

**Response:**
```protobuf
{
  "users": [
    {
      "id": "user-uuid-1",
      "username": "john_doe",
      "email": "john@example.com",
      "role": "staff"
    },
    // ... more users
  ],
  "total": 25,
  "page": 1,
  "page_size": 10
}
```

---

### Change Password

Change user password.

**Method:** `user.UserService/ChangePassword`

**Auth:** Required (Own account or Admin)

**Request:**
```protobuf
{
  "user_id": "user-uuid",
  "old_password": "currentpassword",
  "new_password": "newsecurepassword123"
}
```

**Response:**
```protobuf
{
  "message": "Password changed successfully"
}
```

**Notes:**
- Users can only change their own password
- Admins can change any user's password
- All refresh tokens are invalidated after password change

**Errors:**
- `UNAUTHENTICATED`: Incorrect old password
- `INVALID_ARGUMENT`: New password too weak

---

## Error Codes

| gRPC Code | Description |
|-----------|-------------|
| `OK` | Success |
| `INVALID_ARGUMENT` | Invalid input data |
| `NOT_FOUND` | Resource not found |
| `ALREADY_EXISTS` | Duplicate resource |
| `UNAUTHENTICATED` | Invalid or missing credentials |
| `PERMISSION_DENIED` | Insufficient permissions |
| `INTERNAL` | Internal server error |

---

## Using with grpcurl

### Test Login
```bash
grpcurl -plaintext -d '{
  "username": "admin",
  "password": "password123"
}' localhost:50051 user.UserService/Login
```

### Test with Authentication
```bash
grpcurl -plaintext \
  -H "authorization: Bearer <token>" \
  -d '{"id": "user-uuid"}' \
  localhost:50051 user.UserService/GetUser
```

### List Available Services
```bash
grpcurl -plaintext localhost:50051 list
```

### Describe Service
```bash
grpcurl -plaintext localhost:50051 describe user.UserService
```
