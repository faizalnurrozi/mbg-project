# Database Schema Documentation

This document describes the database schema used in the MBG Inventory Management System. The system uses a relational database (MySQL/PostgreSQL in production, SQLite for local development and testing) managed via GORM.

## Entity Relationship Diagram

```mermaid
erDiagram
    USERS ||--o{ EMPLOYEES : "has profile"
    USERS {
        string ID PK
        string Username
        string Email
        string PasswordHash
        string Role
        bool IsActive
    }

    BRANCHES ||--o{ USERS : "assigned to"
    BRANCHES ||--o{ EMPLOYEES : "manages"
    BRANCHES ||--o{ STOCKS : "holds"
    BRANCHES {
        string ID PK
        string Name
        string Address
    }

    EMPLOYEES ||--o{ SHIFTS : "assigned"
    EMPLOYEES {
        string ID PK
        string Name
        string Position
        string Phone
    }

    CATEGORIES ||--o{ ITEMS : "contains"
    CATEGORIES {
        string ID PK
        string Name
    }

    ITEMS ||--o{ STOCKS : "balance"
    ITEMS ||--o{ STOCK_MOVEMENTS : "history"
    ITEMS {
        string ID PK
        string SKU
        string Name
        string UOM
    }

    STOCKS {
        string ID PK
        string ItemID FK
        string BranchID FK
        float Quantity
    }

    SUPPLIERS ||--o{ PROCUREMENT_ORDERS : "supplies"
    SUPPLIERS {
        string ID PK
        string Name
    }

    PROCUREMENT_ORDERS ||--o{ PROCUREMENT_ORDER_ITEMS : "contains"
    PROCUREMENT_ORDERS {
        string ID PK
        string OrderNumber
        string Status
        float TotalAmount
    }

    SCHOOLS ||--o{ DISTRIBUTION_ORDERS : "receives"
    SCHOOLS {
        string ID PK
        string Name
        string NPSN
    }

    ACCOUNTS ||--o{ JOURNAL_ITEMS : "ledger"
    ACCOUNTS {
        string ID PK
        string Code
        string Name
        string Type
    }

    JOURNAL_ENTRIES ||--o{ JOURNAL_ITEMS : "details"
    JOURNAL_ENTRIES {
        string ID PK
        string ReferenceNumber
        string Status
        string SourceDomain
    }
```

## Core Tables

### Authentication & Users
- **`users`**: Stores user credentials and roles.
- **`refresh_tokens`**: Manages JWT refresh cycles.

### Infrastructure
- **`branches`**: Physical distribution centers or offices.

### Inventory Management
- **`categories`**: Item groupings (e.g., Food, Packaging).
- **`items`**: Catalog of all products/materials.
- **`stocks`**: Current balance of items per branch.
- **`stock_movements`**: Immutable log of stock IN, OUT, and TRANSFERS.

### Source & Procurement
- **`suppliers`**: Vendor information.
- **`procurement_orders`**: Purchase orders sent to suppliers.
- **`procurement_order_items`**: Line items for each purchase.

### Distribution
- **`schools`**: Recipient schools for food distribution.
- **`distribution_orders`**: Shipment records to schools.

### Human Resources & Scheduling
- **`employees`**: Staff profiles linked to users and branches.
- **`shifts`**: Work schedule records.
- **`distribution_schedules`**: Recurring delivery plans for schools.

### Accounting
- **`accounts`**: Chart of Accounts (Assets, Liabilities, etc.).
- **`journal_entries`**: Header for financial transactions.
- **`journal_items`**: Double-entry lines (Debits and Credits).
