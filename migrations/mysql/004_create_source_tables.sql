-- Create suppliers table
CREATE TABLE IF NOT EXISTS suppliers (
    id VARCHAR(36) PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    contact_person VARCHAR(100),
    email VARCHAR(100),
    phone VARCHAR(20),
    address TEXT,
    is_active BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX idx_suppliers_name (name),
    INDEX idx_suppliers_active (is_active)
);

-- Create procurement_orders table
CREATE TABLE IF NOT EXISTS procurement_orders (
    id VARCHAR(36) PRIMARY KEY,
    order_number VARCHAR(50) UNIQUE NOT NULL,
    supplier_id VARCHAR(36) NOT NULL,
    branch_id VARCHAR(36) NOT NULL COMMENT 'Target branch for inventory',
    status ENUM('PENDING', 'ORDERED', 'RECEIVED', 'CANCELLED') DEFAULT 'PENDING',
    order_date DATE NOT NULL,
    expected_date DATE,
    received_date TIMESTAMP,
    total_amount DECIMAL(15, 2) DEFAULT 0.00,
    notes TEXT,
    created_by VARCHAR(36) COMMENT 'User who created the order',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    FOREIGN KEY (supplier_id) REFERENCES suppliers(id),
    FOREIGN KEY (branch_id) REFERENCES branches(id),
    FOREIGN KEY (created_by) REFERENCES users(id),
    INDEX idx_procurement_number (order_number),
    INDEX idx_procurement_status (status),
    INDEX idx_procurement_supplier (supplier_id),
    INDEX idx_procurement_branch (branch_id)
);

-- Create procurement_order_items table
CREATE TABLE IF NOT EXISTS procurement_order_items (
    id VARCHAR(36) PRIMARY KEY,
    order_id VARCHAR(36) NOT NULL,
    item_id VARCHAR(36) NOT NULL,
    quantity DECIMAL(15, 2) NOT NULL,
    unit_price DECIMAL(15, 2) NOT NULL,
    total_price DECIMAL(15, 2) NOT NULL,
    received_quantity DECIMAL(15, 2) DEFAULT 0.00,
    FOREIGN KEY (order_id) REFERENCES procurement_orders(id) ON DELETE CASCADE,
    FOREIGN KEY (item_id) REFERENCES items(id),
    INDEX idx_order_items_order (order_id),
    INDEX idx_order_items_item (item_id)
);
