# Sportify CLI

A command-line interface application for managing a sports store, built with Go and MySQL.

## Features

1. **Product Management** — Create, read, update, delete products
2. **Category Management** — Create, read, update, delete product categories
3. **Customer Management** — Create, read, update, delete customers
4. **Transaction Management** — Create orders and view transaction history
5. **Payment Method Management** — Create, read, update, delete payment methods
6. **Reports**
   - Stock Report — Products sorted by stock level with low/out-of-stock indicators
   - Customer Report — Customers ranked by total number of orders
   - Transaction Report — Full transaction history with grand total

> Users must **log in** before accessing any feature.

---

## High-Level Architecture

```
pairproject-sportify/
├── main.go               # Entry point: DB connect → login → main menu
├── config/
│   └── database.go       # MySQL connection (reads DB_URL env var or prompts)
├── entity/               # Plain structs representing database tables
│   ├── category.go
│   ├── product.go
│   ├── customer.go
│   ├── payment_method.go
│   └── transaction.go
├── handler/              # Business logic — pure functions that take *sql.DB + params
│   ├── auth_handler.go
│   ├── category_handler.go
│   ├── product_handler.go
│   ├── customer_handler.go
│   ├── payment_method_handler.go
│   ├── transaction_handler.go
│   ├── report_handler.go
│   └── *_test.go         # Unit tests (success + failure) for each handler
└── cli/                  # Menu functions — read user input and call handlers
    ├── menu.go            # Main menu loop
    ├── category_menu.go
    ├── product_menu.go
    ├── customer_menu.go
    ├── payment_method_menu.go
    ├── transaction_menu.go
    └── report_menu.go
```

**Flow:** `main.go` → `config` (connect DB) → `handler/auth` (login) → `cli/menu` → `handler/*` (CRUD/reports)

---

## Entity Relationship Diagram

```mermaid
erDiagram
    categories {
        int category_id PK
        varchar name
    }

    products {
        int product_id PK
        varchar name
        decimal price
        text description
        int category_id FK
        int stock
    }

    customers {
        int customer_id PK
        varchar name
        varchar email
        varchar password
        text address
    }

    payment_methods {
        char payment_method_id PK
        varchar name
    }

    transactions {
        char transaction_id PK
        int customer_id FK
        char payment_method_id FK
        timestamp transaction_date
    }

    payments {
        int id PK
        char transaction_id FK
        char payment_method_id FK
        timestamp payment_date
        decimal total_price
    }

    product_transactions {
        char transaction_id FK
        int product_id FK
        int quantity
        decimal price
    }

    categories ||--o{ products : "has"
    customers ||--o{ transactions : "places"
    payment_methods ||--o{ transactions : "used in"
    transactions ||--|| payments : "settled by"
    transactions ||--o{ product_transactions : "contains"
    products ||--o{ product_transactions : "included in"
```

---

## Data Definition

### `categories`
| Column | Type | Description |
|---|---|---|
| `category_id` | INT PK AUTO_INCREMENT | Primary key |
| `name` | VARCHAR(255) NOT NULL | Category name |

### `products`
| Column | Type | Description |
|---|---|---|
| `product_id` | INT PK AUTO_INCREMENT | Primary key |
| `name` | VARCHAR(255) NOT NULL UNIQUE | Product name |
| `price` | DECIMAL(10,2) NOT NULL | Price |
| `description` | TEXT | Optional description |
| `category_id` | INT FK → categories | Category reference |
| `stock` | INT NOT NULL | Available stock |

### `customers`
| Column | Type | Description |
|---|---|---|
| `customer_id` | INT PK AUTO_INCREMENT | Primary key |
| `name` | VARCHAR(255) NOT NULL | Full name |
| `email` | VARCHAR(255) NOT NULL UNIQUE | Login email |
| `password` | VARCHAR(255) NOT NULL | Login password |
| `address` | TEXT | Optional address |

### `payment_methods`
| Column | Type | Description |
|---|---|---|
| `payment_method_id` | CHAR(36) PK DEFAULT UUID() | Primary key (UUID) |
| `name` | VARCHAR(255) NOT NULL | Method name |

### `transactions`
| Column | Type | Description |
|---|---|---|
| `transaction_id` | CHAR(36) PK DEFAULT UUID() | Primary key (UUID) |
| `customer_id` | INT FK → customers | Customer reference |
| `payment_method_id` | CHAR(36) FK → payment_methods | Payment method reference |
| `transaction_date` | TIMESTAMP DEFAULT NOW() | Transaction timestamp |

### `payments`
| Column | Type | Description |
|---|---|---|
| `id` | INT PK AUTO_INCREMENT | Primary key |
| `transaction_id` | CHAR(36) FK → transactions | Transaction reference |
| `payment_method_id` | CHAR(36) FK → payment_methods | Payment method reference |
| `payment_date` | TIMESTAMP DEFAULT NOW() | Payment timestamp |
| `total_price` | DECIMAL(10,2) NOT NULL | Total amount paid |

### `product_transactions`
| Column | Type | Description |
|---|---|---|
| `transaction_id` | CHAR(36) FK → transactions | Transaction reference |
| `product_id` | INT FK → products | Product reference |
| `quantity` | INT NOT NULL | Quantity ordered |
| `price` | DECIMAL(10,2) NOT NULL | Price at time of purchase |

### Relationships
- `categories` → `products` — **One to Many** (one category has many products)
- `customers` → `transactions` — **One to Many** (one customer has many transactions)
- `transactions` ↔ `products` via `product_transactions` — **Many to Many**
- `transactions` → `payments` — **One to One** (one transaction has one payment)

---

## Getting Started

### 1. Start the database with Docker

```bash
docker compose up -d
```

This starts MySQL on port `3306` and auto-runs `ddl.sql` to create all tables.

### 2. Run the application

#### Linux / Mac
```bash
# Run directly
DB_URL="sportify:sportify123@tcp(localhost:3306)/pair_project_phase_1?parseTime=true" go run main.go

# Or build first, then run
go build -o sportify main.go
DB_URL="sportify:sportify123@tcp(localhost:3306)/pair_project_phase_1?parseTime=true" ./sportify
```

#### Windows PowerShell
```powershell
# Run directly
$env:DB_URL="sportify:sportify123@tcp(localhost:3306)/pair_project_phase_1?parseTime=true"; go run main.go

# Or build first, then run
go build -o sportify.exe main.go
$env:DB_URL="sportify:sportify123@tcp(localhost:3306)/pair_project_phase_1?parseTime=true"; ./sportify.exe
```

#### Windows CMD
```cmd
:: Run directly
set DB_URL=sportify:sportify123@tcp(localhost:3306)/pair_project_phase_1?parseTime=true && go run main.go

:: Or build first, then run
go build -o sportify.exe main.go
set DB_URL=sportify:sportify123@tcp(localhost:3306)/pair_project_phase_1?parseTime=true && sportify.exe
```

#### Without env var (all platforms)
```bash
go run main.go
# The app will prompt: "Enter database URL (user:password@tcp(host:port)/dbname):"
# Enter: sportify:sportify123@tcp(localhost:3306)/pair_project_phase_1
```

Default login credentials (seeded by `ddl.sql`):
- Email: `admin@sportify.com`
- Password: `admin123`

### 3. Using the Application

After logging in, the main menu appears. Follow this recommended order when using the app for the first time:

**Step 1 — Add Categories** (option `2`)
```
--- Category Management ---
1. View All Categories
2. Add Category        ← start here
3. Update Category
4. Delete Category
0. Back
```
Example categories: `Footwear`, `Apparel`, `Equipment`

---

**Step 2 — Add Products** (option `1`)
```
--- Product Management ---
2. Add Product
```
You will be asked for: name, price, description, category ID, and stock quantity.

---

**Step 3 — Add Payment Methods** (option `5`)
```
--- Payment Method Management ---
2. Add Payment Method
```
Example: `Credit Card`, `Cash`, `Bank Transfer`

---

**Step 4 — Add Customers** (option `3`)
```
--- Customer Management ---
2. Add Customer
```
You will be asked for: name, email, password, and address.

---

**Step 5 — Create a Transaction** (option `4`)
```
--- Transaction Management ---
2. Create Transaction
```
Flow:
1. Select a customer by ID
2. Select a payment method by number
3. Add products one by one (enter product ID and quantity)
4. Enter `0` when done adding products → transaction is saved

---

**Step 6 — View Reports** (option `6`)
```
--- Reports ---
1. Stock Report       → products sorted by stock (low stock flagged)
2. Customer Report    → customers ranked by total orders
3. Transaction Report → all transactions with grand total
```

---

### 4. Run unit tests

```bash
go test ./handler/... -v
```

---

## Environment Variables

| Variable | Description | Example |
|---|---|---|
| `DB_URL` | MySQL DSN connection string | `user:pass@tcp(host:3306)/dbname?parseTime=true` |

> **Note:** Always include `?parseTime=true` in the DSN so MySQL `TIMESTAMP` columns are parsed into Go `time.Time`.
