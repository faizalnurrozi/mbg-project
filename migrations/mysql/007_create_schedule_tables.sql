-- Create shifts table
CREATE TABLE IF NOT EXISTS shifts (
    id VARCHAR(36) PRIMARY KEY,
    employee_id VARCHAR(36) NOT NULL,
    branch_id VARCHAR(36) NOT NULL,
    start_time DATETIME NOT NULL,
    end_time DATETIME NOT NULL,
    status ENUM('SCHEDULED', 'ONGOING', 'COMPLETED', 'CANCELLED', 'ABSENT') DEFAULT 'SCHEDULED',
    notes TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    FOREIGN KEY (employee_id) REFERENCES employees(id),
    FOREIGN KEY (branch_id) REFERENCES branches(id),
    INDEX idx_shifts_employee (employee_id),
    INDEX idx_shifts_branch (branch_id),
    INDEX idx_shifts_time (start_time, end_time),
    INDEX idx_shifts_status (status)
);

-- Create distribution_schedules table
CREATE TABLE IF NOT EXISTS distribution_schedules (
    id VARCHAR(36) PRIMARY KEY,
    school_id VARCHAR(36) NOT NULL,
    branch_id VARCHAR(36) NOT NULL,
    scheduled_date DATE NOT NULL,
    status ENUM('PENDING', 'PROCESSED', 'CANCELLED') DEFAULT 'PENDING',
    recurrence ENUM('ONCE', 'WEEKLY', 'MONTHLY') DEFAULT 'ONCE',
    notes TEXT,
    created_by VARCHAR(36),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    FOREIGN KEY (school_id) REFERENCES schools(id),
    FOREIGN KEY (branch_id) REFERENCES branches(id),
    FOREIGN KEY (created_by) REFERENCES users(id),
    INDEX idx_dist_sched_school (school_id),
    INDEX idx_dist_sched_date (scheduled_date),
    INDEX idx_dist_sched_status (status)
);
