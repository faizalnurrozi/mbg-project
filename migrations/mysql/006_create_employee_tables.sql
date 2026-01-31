-- Create employees table
CREATE TABLE IF NOT EXISTS employees (
    id VARCHAR(36) PRIMARY KEY,
    name VARCHAR(150) NOT NULL,
    position VARCHAR(50) NOT NULL COMMENT 'Role/Title (DRIVER, WAREHOUSE, ADMIN, etc.)',
    branch_id VARCHAR(36) NOT NULL,
    user_id VARCHAR(36) UNIQUE COMMENT 'Link to system user account',
    phone VARCHAR(20),
    email VARCHAR(100),
    address TEXT,
    is_active BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    FOREIGN KEY (branch_id) REFERENCES branches(id),
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE SET NULL,
    INDEX idx_employees_name (name),
    INDEX idx_employees_branch (branch_id),
    INDEX idx_employees_position (position)
);
