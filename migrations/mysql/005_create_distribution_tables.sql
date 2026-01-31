-- Create schools table
CREATE TABLE IF NOT EXISTS schools (
    id VARCHAR(36) PRIMARY KEY,
    name VARCHAR(150) NOT NULL,
    npsn VARCHAR(20) UNIQUE COMMENT 'National School Identification Number',
    contact_person VARCHAR(100),
    phone VARCHAR(20),
    email VARCHAR(100),
    address TEXT,
    is_active BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX idx_schools_name (name),
    INDEX idx_schools_npsn (npsn)
);

-- Create distribution_orders table
CREATE TABLE IF NOT EXISTS distribution_orders (
    id VARCHAR(36) PRIMARY KEY,
    order_number VARCHAR(50) UNIQUE NOT NULL,
    school_id VARCHAR(36) NOT NULL,
    branch_id VARCHAR(36) NOT NULL COMMENT 'Source branch for inventory',
    status ENUM('PENDING', 'SHIPPED', 'DELIVERED', 'RETURNED', 'CANCELLED') DEFAULT 'PENDING',
    order_date DATE NOT NULL,
    shipped_date TIMESTAMP NULL,
    delivered_date TIMESTAMP NULL,
    notes TEXT,
    created_by VARCHAR(36) COMMENT 'User who created the order',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    FOREIGN KEY (school_id) REFERENCES schools(id),
    FOREIGN KEY (branch_id) REFERENCES branches(id),
    FOREIGN KEY (created_by) REFERENCES users(id),
    INDEX idx_dist_number (order_number),
    INDEX idx_dist_status (status),
    INDEX idx_dist_school (school_id),
    INDEX idx_dist_branch (branch_id)
);

-- Create distribution_order_items table
CREATE TABLE IF NOT EXISTS distribution_order_items (
    id VARCHAR(36) PRIMARY KEY,
    order_id VARCHAR(36) NOT NULL,
    item_id VARCHAR(36) NOT NULL,
    quantity DECIMAL(15, 2) NOT NULL,
    delivered_quantity DECIMAL(15, 2) DEFAULT 0.00,
    FOREIGN KEY (order_id) REFERENCES distribution_orders(id) ON DELETE CASCADE,
    FOREIGN KEY (item_id) REFERENCES items(id),
    INDEX idx_dist_items_order (order_id)
);
