-- Create branches table
CREATE TABLE IF NOT EXISTS branches (
    id VARCHAR(36) PRIMARY KEY,
    code VARCHAR(20) UNIQUE NOT NULL,
    name VARCHAR(100) NOT NULL,
    address TEXT,
    phone VARCHAR(20),
    parent_branch_id VARCHAR(36),
    manager_id VARCHAR(36),
    level INT DEFAULT 0,
    is_active BOOLEAN DEFAULT TRUE,
    metadata JSON,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    
    INDEX idx_branches_code (code),
    INDEX idx_branches_parent (parent_branch_id),
    INDEX idx_branches_manager (manager_id),
    INDEX idx_branches_level (level),
    INDEX idx_branches_active (is_active),
    FOREIGN KEY (parent_branch_id) REFERENCES branches(id) ON DELETE RESTRICT,
    FOREIGN KEY (manager_id) REFERENCES users(id) ON DELETE SET NULL
);
