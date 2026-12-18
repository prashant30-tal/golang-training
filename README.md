# POC-7: Device Store with Instalments & Trade-in

**Milestone 1 (M1) — Customer, Catalogue & Inventory Microservices**

A backend system built using **Go, Gin, and MySQL 8**, following a microservices architecture. The first milestone establishes customer authentication, product catalogue management, SKU management, and inventory tracking.

---

## 1. Project Overview

The goal of this project is to build the backend for an online device store where customers can browse devices, view their variants, and check stock availability.

The system is divided into independently deployable microservices. Each service owns its business logic and database.

### M1 Features

- Customer registration and login.
- Password hashing using bcrypt.
- JWT-based authentication and authorization.
- Product catalogue management.
- SKU and device variant management.
- Inventory management at SKU level.
- Input validation and structured error handling.
- Independent MySQL databases for each microservice.
- Graceful HTTP server shutdown.

### Technology Stack

| Technology | Purpose |
|---|---|
| Go | Backend development |
| Gin | HTTP routing and middleware |
| MySQL 8 | Relational database |
| `database/sql` | Database connectivity |
| JWT | Authentication |
| bcrypt | Password hashing |
| `godotenv` | Environment configuration |
| `log/slog` | Structured logging |
| `context` | Request cancellation and timeouts |

---

## 2. System Architecture

The application follows a microservices architecture.

Each microservice has its own HTTP server, business logic, repository layer, and database.

```mermaid
flowchart TD
    Client[Client / Postman / cURL]

    Client --> Customer[Customer Service :8081]
    Client --> Catalogue[Catalogue Service :8082]
    Client --> Inventory[Inventory Service :8083]

    Customer --> CustomerDB[(customer_db)]
    Catalogue --> CatalogueDB[(catalogue_db)]
    Inventory --> InventoryDB[(inventory_db)]
```

### Microservice Responsibilities

| Service | Port | Database | Responsibility |
|---|---:|---|---|
| Customer Service | 8081 | customer_db | Registration, login, JWT and customer profile |
| Catalogue Service | 8082 | catalogue_db | Products and SKU management |
| Inventory Service | 8083 | inventory_db | Stock management per SKU |

**Important architectural decisions:**

1. Each microservice owns its database.
2. No service directly accesses another service's database.
3. Services are independently deployable and runnable.
4. Services communicate through HTTP APIs when cross-service communication is required.
5. Inventory stores the SKU identifier but does not maintain a cross-database foreign key to Catalogue.

All three databases can run on the same locally installed MySQL server while maintaining logical separation.

---

## 3. Database Design

The system uses three independent MySQL databases.

### 3.1 Customer Database — `customer_db`

Stores customer information and authentication credentials.

**Table: `customers`**

| Column | Data Type | Constraints | Description |
|---|---|---|---|
| id | BIGINT UNSIGNED | Primary Key, Auto Increment | Customer identifier |
| name | VARCHAR(100) | NOT NULL | Customer name |
| email | VARCHAR(255) | UNIQUE, NOT NULL | Customer email |
| password_hash | VARCHAR(255) | NOT NULL | bcrypt password hash |
| created_at | TIMESTAMP(3) | NOT NULL | Creation timestamp |
| updated_at | TIMESTAMP(3) | NOT NULL | Last update timestamp |

**Important design decisions:**

- Email has a unique constraint to prevent duplicate registrations.
- Passwords are never stored in plain text.
- Only the password hash is persisted.
- The password hash is excluded from API responses.

### 3.2 Catalogue Database — `catalogue_db`

The Catalogue Service maintains two tables: `products` and `skus`.

**Table: `products`**

| Column | Data Type | Constraints | Description |
|---|---|---|---|
| id | BIGINT UNSIGNED | Primary Key, Auto Increment | Product identifier |
| name | VARCHAR(255) | NOT NULL | Product name |
| brand | VARCHAR(100) | NOT NULL | Brand |
| description | TEXT | | Product description |
| created_at | TIMESTAMP(3) | NOT NULL | Creation timestamp |
| updated_at | TIMESTAMP(3) | NOT NULL | Last update timestamp |

**Table: `skus`**

| Column | Data Type | Constraints | Description |
|---|---|---|---|
| id | BIGINT UNSIGNED | Primary Key, Auto Increment | SKU identifier |
| product_id | BIGINT UNSIGNED | Foreign Key | Associated product |
| sku_code | VARCHAR(100) | UNIQUE, NOT NULL | Unique SKU code |
| color | VARCHAR(50) | NOT NULL | Device color |
| storage_gb | INT UNSIGNED | NOT NULL | Storage capacity |
| price_paise | BIGINT UNSIGNED | NOT NULL | Price in paise |
| created_at | TIMESTAMP(3) | NOT NULL | Creation timestamp |
| updated_at | TIMESTAMP(3) | NOT NULL | Last update timestamp |

**Relationship:**

A product can have multiple SKUs. Each SKU belongs to exactly one product.

```mermaid
erDiagram
    PRODUCTS ||--o{ SKUS : has

    PRODUCTS {
        bigint id PK
        varchar name
        varchar brand
        text description
        timestamp created_at
        timestamp updated_at
    }

    SKUS {
        bigint id PK
        bigint product_id FK
        varchar sku_code UK
        varchar color
        int storage_gb
        bigint price_paise
        timestamp created_at
        timestamp updated_at
    }
```

For example, a smartphone can have multiple variants based on color and storage capacity. Each variant has its own SKU and price.

### 3.3 Inventory Database — `inventory_db`

The Inventory Service maintains stock independently for every SKU.

**Table: `inventory`**

| Column | Data Type | Constraints | Description |
|---|---|---|---|
| id | BIGINT UNSIGNED | Primary Key, Auto Increment | Inventory record identifier |
| sku_id | BIGINT UNSIGNED | UNIQUE, NOT NULL | Catalogue SKU identifier |
| quantity | INT UNSIGNED | NOT NULL | Available stock quantity |
| created_at | TIMESTAMP(3) | NOT NULL | Creation timestamp |
| updated_at | TIMESTAMP(3) | NOT NULL | Last update timestamp |

**Relationship with Catalogue:**

```mermaid
flowchart LR
    Products[products] -->|One-to-Many| SKUs[skus]
    SKUs -.->|sku_id reference| Inventory[inventory]
```

The `sku_id` in Inventory represents the identifier owned by Catalogue.

There is intentionally no foreign key between these databases because each microservice owns its database independently.

**Why stock is maintained per SKU:**

Consider a product with these variants:

| SKU | Color | Storage | Quantity |
|---|---|---:|---:|
| PHONE-BLK-128 | Black | 128 GB | 10 |
| PHONE-BLU-128 | Blue | 128 GB | 5 |
| PHONE-BLK-256 | Black | 256 GB | 3 |

Each SKU has its own inventory record. This allows the system to track availability at the variant level instead of maintaining one stock quantity for the entire product.

---

## 4. Microservice API Documentation

Base URLs:

| Service | Base URL |
|---|---|
| Customer | `http://localhost:8081` |
| Catalogue | `http://localhost:8082` |
| Inventory | `http://localhost:8083` |

### 4.1 Customer Service

Responsible for customer registration, authentication, and profile retrieval.

| Method | Endpoint | Authentication | Description |
|---|---|---|---|
| GET | `/health` | No | Health check |
| POST | `/api/v1/auth/register` | No | Register customer |
| POST | `/api/v1/auth/login` | No | Authenticate customer |
| GET | `/api/v1/customers/me` | JWT | Retrieve logged-in customer |

**Register Customer**

`POST /api/v1/auth/register`

Request:

```json
{
  "name": "John Doe",
  "email": "john@example.com",
  "password": "Password@123"
}
```

Expected result: `201 Created`

**Login**

`POST /api/v1/auth/login`

Request:

```json
{
  "email": "john@example.com",
  "password": "Password@123"
}
```

Successful login returns an access token:

```json
{
  "access_token": "<JWT_TOKEN>",
  "token_type": "Bearer",
  "expires_in": 86400
}
```

**Get Logged-in Customer**

`GET /api/v1/customers/me`

Header:

```http
Authorization: Bearer <JWT_TOKEN>
```

Returns the authenticated customer's profile.

**Authentication flow:**

1. Customer registers with name, email, and password.
2. Password is hashed using bcrypt.
3. Customer information is saved in MySQL.
4. During login, the submitted password is compared with the stored hash.
5. If credentials are valid, a JWT is generated.
6. Protected endpoints validate the JWT before processing the request.

### 4.2 Catalogue Service

Responsible for managing products and their SKU variants.

| Method | Endpoint | Description |
|---|---|---|
| GET | `/health` | Health check |
| POST | `/api/v1/products` | Create product |
| GET | `/api/v1/products` | Retrieve all products |
| GET | `/api/v1/products/:id` | Retrieve product details |
| POST | `/api/v1/products/:id/skus` | Create SKU for a product |
| GET | `/api/v1/skus/:id` | Retrieve SKU details |

**Create Product**

`POST /api/v1/products`

Example request:

```json
{
  "name": "Smartphone X",
  "brand": "ExampleBrand",
  "description": "Latest smartphone"
}
```

**Create SKU**

`POST /api/v1/products/:id/skus`

Example request:

```json
{
  "sku_code": "PHONE-BLK-128",
  "color": "Black",
  "storage_gb": 128,
  "price_paise": 4999900
}
```

**Get Product Details**

`GET /api/v1/products/:id`

Returns product information along with its associated SKUs.

### 4.3 Inventory Service

Responsible for managing and retrieving stock quantities for individual SKUs.

| Method | Endpoint | Description |
|---|---|---|
| GET | `/health` | Health check |
| PUT | `/api/v1/inventory/skus/:skuID` | Set stock for a SKU |
| GET | `/api/v1/inventory/skus/:skuID` | Retrieve stock for a SKU |
| GET | `/api/v1/inventory` | Retrieve inventory records |

**Set Stock**

`PUT /api/v1/inventory/skus/:skuID`

Example:

`PUT /api/v1/inventory/skus/1`

Request:

```json
{
  "quantity": 10
}
```

This operation sets the SKU's stock quantity. If an inventory record already exists, its quantity is updated; otherwise, a new record is created.

**Get Stock**

`GET /api/v1/inventory/skus/1`

Returns the inventory information for the specified SKU.

---

## 5. Project Structure

Each microservice is maintained as an independent Go module.

Example structure:

```text
customer-service/
├── cmd/
│   └── server/
│       └── main.go
├── internal/
│   ├── auth/
│   │   └── jwt.go
│   ├── config/
│   │   └── config.go
│   ├── customer/
│   │   ├── handler.go
│   │   ├── model.go
│   │   ├── repository.go
│   │   ├── service.go
│   │   └── service_test.go
│   ├── database/
│   │   └── mysql.go
│   └── server/
│       └── router.go
├── migrations/
├── .env
├── .gitignore
├── go.mod
└── go.sum
```

Catalogue Service and Inventory Service follow a similar layered structure.

### Application Layers

```text
HTTP Request
     |
     v
   Router
     |
     v
 Middleware
     |
     v
   Handler
     |
     v
   Service
     |
     v
  Repository
     |
     v
   MySQL
```

| Layer | Responsibility |
|---|---|
| Router | Registers API endpoints and middleware |
| Middleware | Authentication, recovery, logging |
| Handler | Handles HTTP requests and responses |
| Service | Contains business logic and validation |
| Repository | Executes database operations |
| Database | Persists application data |

This separation keeps HTTP handling, business logic, and database operations independent of one another.

---

## 6. Running the Project Locally

### Prerequisites

- Go installed.
- MySQL 8 installed and running.
- Git installed.
- Postman or cURL for API testing.

### Step 1: Clone the Repository

```bash
git clone <YOUR_REPOSITORY_URL>
cd <YOUR_REPOSITORY_DIRECTORY>
```

### Step 2: Create the Databases

Create the three databases in MySQL:

```sql
CREATE DATABASE customer_db;
CREATE DATABASE catalogue_db;
CREATE DATABASE inventory_db;
```

### Step 3: Run Database Migrations

Each service contains its own SQL migration files.

Execute the relevant migration against its database.

Example using MySQL CLI:

```bash
mysql -u root -p customer_db < customer-service/migrations/001_create_customers.sql

mysql -u root -p catalogue_db < catalogue-service/migrations/001_create_catalogue_tables.sql

mysql -u root -p inventory_db < inventory-service/migrations/001_create_inventory_tables.sql
```

Adjust paths if your repository uses a different directory layout.

### Step 4: Configure Environment Variables

Create a `.env` file inside each microservice's root directory.

**Customer Service**

```env
HTTP_PORT=8081

DB_DSN=customer_app:your_password@tcp(127.0.0.1:3306)/customer_db?parseTime=true

JWT_SECRET=replace_with_a_random_secret
JWT_ISSUER=device-store
```

**Catalogue Service**

```env
HTTP_PORT=8082

DB_DSN=catalogue_app:your_password@tcp(127.0.0.1:3306)/catalogue_db?parseTime=true
```

**Inventory Service**

```env
HTTP_PORT=8083

DB_DSN=inventory_app:your_password@tcp(127.0.0.1:3306)/inventory_db?parseTime=true
```

Replace the database credentials with your local MySQL credentials.

Generate a strong random JWT signing secret and keep it consistent across restarts. The JWT issuer is an application-defined identifier.

**Important:** Do not commit `.env` files or real credentials to GitHub.

### Step 5: Install Dependencies and Start Services

Open three separate terminals.

**Terminal 1 — Customer Service**

```bash
cd customer-service
go mod tidy
go run ./cmd/server
```

**Terminal 2 — Catalogue Service**

```bash
cd catalogue-service
go mod tidy
go run ./cmd/server
```

**Terminal 3 — Inventory Service**

```bash
cd inventory-service
go mod tidy
go run ./cmd/server
```

All three services should now be running independently.

---

## 7. Demo Execution Flow

The following sequence demonstrates the complete M1 functionality.

### Demo 1: Verify Service Health

```bash
curl http://localhost:8081/health
curl http://localhost:8082/health
curl http://localhost:8083/health
```

Verify that all three services are running.

### Demo 2: Register a Customer

```bash
curl -X POST http://localhost:8081/api/v1/auth/register \
-H "Content-Type: application/json" \
-d '{
  "name": "John Doe",
  "email": "john@example.com",
  "password": "Password@123"
}'
```

Explain that the password is hashed using bcrypt before being persisted.

Try registering the same email again to demonstrate duplicate email handling. The expected response is `409 Conflict`.

### Demo 3: Login and Generate JWT

```bash
curl -X POST http://localhost:8081/api/v1/auth/login \
-H "Content-Type: application/json" \
-d '{
  "email": "john@example.com",
  "password": "Password@123"
}'
```

Copy the returned access token.

### Demo 4: Access Protected Customer Endpoint

```bash
curl http://localhost:8081/api/v1/customers/me \
-H "Authorization: Bearer <JWT_TOKEN>"
```

Explain that the authentication middleware validates the JWT before allowing access to the endpoint.

### Demo 5: Create a Product

```bash
curl -X POST http://localhost:8082/api/v1/products \
-H "Content-Type: application/json" \
-d '{
  "name": "Smartphone X",
  "brand": "ExampleBrand",
  "description": "Latest smartphone"
}'
```

Note the returned product ID.

### Demo 6: Create SKU Variants

Use the product ID returned in the previous step.

```bash
curl -X POST http://localhost:8082/api/v1/products/1/skus \
-H "Content-Type: application/json" \
-d '{
  "sku_code": "PHONE-BLK-128",
  "color": "Black",
  "storage_gb": 128,
  "price_paise": 4999900
}'
```

Create another SKU for the same product with a different color or storage capacity.

Explain the one-to-many relationship between products and SKUs.

### Demo 7: Retrieve Product Details

```bash
curl http://localhost:8082/api/v1/products/1
```

Show how one product contains multiple SKU variants.

### Demo 8: Set Inventory for a SKU

Use the actual SKU ID returned by Catalogue Service.

```bash
curl -X PUT http://localhost:8083/api/v1/inventory/skus/1 \
-H "Content-Type: application/json" \
-d '{
  "quantity": 10
}'
```

### Demo 9: Retrieve SKU Inventory

```bash
curl http://localhost:8083/api/v1/inventory/skus/1
```

Show that stock is maintained separately for each SKU.

Also demonstrate:

```bash
curl http://localhost:8083/api/v1/inventory
```

**Note:** Replace example IDs with the IDs returned by your actual API responses. The SKU ID used by Inventory must be the ID generated by Catalogue Service.

---

## 8. Error Handling and Reliability

The services include validation and error handling at different layers.

### Input Validation

Invalid or missing request fields are rejected before business logic executes.

### Application-Level Errors

Expected errors such as invalid credentials, duplicate email, and missing records are represented using application-level errors.

### Database Errors

Database-specific errors are translated into meaningful application errors where appropriate.

For example, MySQL duplicate-key error `1062` is translated into a duplicate-email error in Customer Service.

### Unexpected Errors and Panics

- Unexpected errors are logged using structured logging.
- Clients receive generic internal server error responses rather than database details.
- Gin recovery middleware prevents an unhandled panic from crashing the HTTP server.

### Context and Graceful Shutdown

- Request contexts are propagated through service and repository layers.
- Database operations use context-aware methods.
- The HTTP server handles shutdown signals.
- Graceful shutdown allows ongoing requests to complete within a configured timeout.

---

## 9. Important Design Decisions

### Why Microservices?

Each business capability is isolated into an independently deployable service. This provides clear ownership and allows services to evolve independently.

### Why Separate Databases?

Each service owns its data. This avoids tight coupling between services and prevents one service from depending directly on another service's database schema.

### Why JWT?

JWT provides stateless authentication. After successful login, the client receives a signed token and sends it with subsequent protected requests.

### Why bcrypt?

bcrypt is designed for password hashing and includes a salt. Passwords are not stored in plain text.

### Why Separate Product and SKU Tables?

A product can have multiple variants. Separating products and SKUs avoids duplicating product-level information and enables independent stock tracking for each variant.

### Why Store Price in Paise?

The catalogue stores prices as integer paise instead of floating-point values. This avoids floating-point precision issues when handling monetary amounts.

---

## 10. Current Scope and Future Milestones

M1 establishes the foundation of the Device Store.

| Milestone | Planned Capability |
|---|---|
| M1 | Customer authentication, product catalogue, SKU and inventory management |
| M2 | API Gateway / BFF |
| Later milestones | Order management, inventory reservation, payment integration, instalments, trade-in, and Saga orchestration |

Future order and payment workflows will build on the services implemented in M1.

---

## 11. M1 Acceptance Checklist

- [ ] Customer registration works.
- [ ] Duplicate customer email is rejected.
- [ ] Customer passwords are stored as bcrypt hashes.
- [ ] Customer login returns a JWT.
- [ ] Protected customer endpoint validates JWT.
- [ ] Products can be created and retrieved.
- [ ] Multiple SKUs can be associated with a product.
- [ ] SKU details can be retrieved.
- [ ] Inventory can be set for an individual SKU.
- [ ] Inventory can be retrieved by SKU.
- [ ] All three services run independently.
- [ ] Each service uses its own MySQL database.
- [ ] Input validation and error handling work as expected.

---

## 12. Conclusion

M1 establishes the core backend foundation for the Device Store using Go microservices.

The implementation demonstrates:

- Microservice architecture and database ownership.
- REST API development using Gin.
- Layered architecture and dependency injection.
- MySQL schema design and relational modelling.
- Secure authentication using bcrypt and JWT.
- SKU-level inventory management.
- Context propagation, error handling, and graceful shutdown.

The next milestones will extend this foundation to support the complete device purchasing workflow, including instalments, trade-in, payment processing, and distributed transaction management.
