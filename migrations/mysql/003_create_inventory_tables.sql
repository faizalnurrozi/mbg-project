-- Create categories table
CREATE TABLE IF NOT EXISTS categories (
    id VARCHAR(36) PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    description TEXT,
    parent_id VARCHAR(36),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    FOREIGN KEY (parent_id) REFERENCES categories(id) ON DELETE SET NULL,
    INDEX idx_categories_parent (parent_id)
);

-- Create items table
CREATE TABLE IF NOT EXISTS items (
    id VARCHAR(36) PRIMARY KEY,
    sku VARCHAR(50) UNIQUE NOT NULL,
    name VARCHAR(255) NOT NULL,
    description TEXT,
    uom VARCHAR(20) NOT NULL COMMENT 'Unit of Measure (Kg, Pcs, Liter, etc.)',
    category_id VARCHAR(36),
    is_active BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    FOREIGN KEY (category_id) REFERENCES categories(id) ON DELETE SET NULL,
    INDEX idx_items_sku (sku),
    INDEX idx_items_category (category_id),
    INDEX idx_items_active (is_active)
);

-- Create stocks table (Real-time stock level per branch)
CREATE TABLE IF NOT EXISTS stocks (
    id VARCHAR(36) PRIMARY KEY,
    item_id VARCHAR(36) NOT NULL,
    branch_id VARCHAR(36) NOT NULL,
    quantity DECIMAL(15, 2) DEFAULT 0.00,
    min_stock DECIMAL(15, 2) DEFAULT 0.00,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    UNIQUE KEY idx_item_branch (item_id, branch_id),
    FOREIGN KEY (item_id) REFERENCES items(id) ON DELETE CASCADE,
    FOREIGN KEY (branch_id) REFERENCES branches(id) ON DELETE CASCADE,
    INDEX idx_stocks_branch (branch_id)
);

-- Create stock_movements table (Audit trail for all changes)
CREATE TABLE IF NOT EXISTS stock_movements (
    id VARCHAR(36) PRIMARY KEY,
    item_id VARCHAR(36) NOT NULL,
    source_branch_id VARCHAR(36),
    dest_branch_id VARCHAR(36),
    type ENUM('IN', 'OUT', 'TRANSFER', 'ADJUSTMENT') NOT NULL,
    quantity DECIMAL(15, 2) NOT NULL,
    previous_quantity DECIMAL(15, 2) NOT NULL,
    reference_id VARCHAR(50) COMMENT 'Reference to purchase, sale, or distribution ID',
    notes TEXT,
    user_id VARCHAR(36) COMMENT 'User who performed the action',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (item_id) REFERENCES items(id) ON DELETE CASCADE,
    FOREIGN KEY (source_branch_id) REFERENCES branches(id) ON DELETE SET NULL,
    FOREIGN KEY (dest_branch_id) REFERENCES branches(id) ON DELETE SET NULL,
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE SET NULL,
    INDEX idx_movements_item (item_id),
    INDEX idx_movements_type (type),
    INDEX idx_movements_created (created_at)
);
