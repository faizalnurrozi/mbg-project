# Testing Guide for MBG Inventory System

## Overview

This guide covers testing strategies for the MBG Inventory Management System.

## Test Structure

```
internal/
├── domain/
│   └── user/
│       └── entity_test.go      # Domain model tests
├── service/
│   └── user_service_test.go    # Service layer tests with mocks
└── repository/
    └── user_repository_test.go # Integration tests (future)
```

## Running Tests

### All Tests
```bash
make test
```

### Unit Tests Only
```bash
make test-unit
```

### Integration Tests
```bash
make test-integration
```

### With Coverage
```bash
make coverage
```

This will generate:
- `coverage.out` - Coverage data
- `coverage.html` - HTML coverage report

## Writing Tests

### Unit Tests

Unit tests should:
- Use mocks for external dependencies
- Test business logic in isolation
- Be fast and deterministic
- Not require database or external services

Example:
```go
func TestUserService_Register(t *testing.T) {
    // Setup mocks
    repo := newMockUserRepository()
    jwtManager := jwt.NewManager(testConfig)
    logger := logger.NewDefaultLogger()
    
    svc := NewUserService(repo, jwtManager, nil, logger)
    
    // Test
    user, err := svc.Register(ctx, input)
    
    // Assert
    assert.NoError(t, err)
    assert.Equal(t, "testuser", user.Username)
}
```

### Integration Tests

Integration tests should:
- Use real database (via testcontainers or test DB)
- Test full workflows
- Clean up data after tests
- Run with `-run Integration` flag

Mark integration tests with build tag:
```go
// +build integration

package user_test
```

### Test Naming Convention

- `Test<Function>_<Scenario>` format
- Descriptive scenario names
- Group related tests with subtests

Example:
```go
func TestUserService_Login(t *testing.T) {
    t.Run("Successful login", func(t *testing.T) {
        // ...
    })
    
    t.Run("Invalid credentials", func(t *testing.T) {
        // ...
    })
    
    t.Run("Inactive user", func(t *testing.T) {
        // ...
    })
}
```

## Mock Implementation

### Repository Mocks

Use in-memory maps for simple mocking:

```go
type mockUserRepository struct {
    users map[string]*User
}

func (m *mockUserRepository) Create(ctx context.Context, user *User) error {
    m.users[user.ID] = user
    return nil
}
```

### Advanced Mocking

For complex scenarios, consider using:
- `testify/mock` - Mock generation
- `gomock` - Google's mocking framework

## Test Coverage Goals

- **Services**: > 80% coverage
- **Repositories**: > 70% coverage
- **Handlers**: > 60% coverage
- **Overall**: > 75% coverage

## CI/CD Integration

Tests run automatically on:
- Pull requests
- Commits to main branch
- Release tags

Required checks:
- All tests pass
- Coverage threshold met
- No race conditions detected

## Best Practices

1. **Arrange-Act-Assert Pattern**
   ```go
   // Arrange
   user := &User{...}
   
   // Act
   err := service.Create(ctx, user)
   
   // Assert
   assert.NoError(t, err)
   ```

2. **Table-Driven Tests**
   ```go
   tests := []struct {
       name    string
       input   string
       want    bool
   }{
       {"valid", "admin", true},
       {"invalid", "fake", false},
   }
   
   for _, tt := range tests {
       t.Run(tt.name, func(t *testing.T) {
           got := IsValidRole(tt.input)
           assert.Equal(t, tt.want, got)
       })
   }
   ```

3. **Test Helpers**
   - Create factory functions for test data
   - Reuse setup code across tests
   - Clean abstractions for common patterns

4. **Parallel Tests**
   ```go
   func TestConcurrentSafe(t *testing.T) {
       t.Parallel()
       // Test code
   }
   ```

## Troubleshooting

### Tests Failing Locally
- Check database connection
- Verify .env configuration
- Clear test data

### Race Conditions
Run tests with race detector:
```bash
go test -race ./...
```

### Flaky Tests
- Use fixed timestamps in tests
- Mock time-dependent functions
- Avoid sleep() calls

## Future Enhancements

- [ ] Add testcontainers for database tests
- [ ] Implement benchmark tests
- [ ] Add mutation testing
- [ ] Generate test coverage badges
- [ ] Add performance regression tests
