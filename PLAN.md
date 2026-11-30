# RestoBill — Complete Mentorship Plan

## The Golden Rule: Backend First, Always

**Why?** The backend is the brain. The frontend is just a face. You can test your entire billing logic with Postman/curl before writing a single line of React. Real companies build APIs first, then multiple frontends consume them (web, mobile, tablet).

---

## Phase 0: Foundation (Day 1-2)

### What to do FIRST before writing any code:

1. **Set up Git repo** with proper `.gitignore`
2. **Design the database schema** on paper/whiteboard
3. **List your API endpoints** (what URLs will exist)
4. **Then** start coding the backend

### Mistakes to Avoid Early:

- ❌ Don't start with the frontend — you'll redesign it 5 times
- ❌ Don't build auth first — build core features, add auth later
- ❌ Don't try microservices — start monolith, split later
- ❌ Don't over-engineer — no caching, no message queues, no Kubernetes yet
- ❌ Don't skip database design — a bad schema ruins everything

---

## Architecture Decision: Monolith First

```
Week 1-8: Monolith (single Go binary + single PostgreSQL database)
Later:    Split into microservices ONLY if needed
```

**Why monolith first?**

- Simpler to develop, debug, and deploy
- One codebase, one database, one deployment
- You can always extract services later
- Even Uber and Netflix started as monoliths

**When to split into microservices (much later):**

- When different teams own different features
- When one part needs to scale independently (e.g., order processing vs reporting)
- When deployments of one feature break another

---

## Tech Stack

| Layer | Choice | Why |
|-------|--------|-----|
| **Frontend** | React (Vite) | Fast, component-based UI, great for interactive POS interfaces |
| **Backend** | Go + Gin | Fast, single binary, great concurrency, Gin is simple and popular |
| **Database** | PostgreSQL | Reliable for financial data, strong relational support |
| **Auth** | JWT | Stateless, simple, works well for REST APIs |
| **Receipts** | PDF generation (gofpdf) | For printable bills |
| **Docs** | Swagger (gin-swagger) | Professional API documentation |

---

## Weekly Roadmap

### Week 1: Database + Project Setup

#### Phase 1: Project Skeleton (Day 1)
- [x] Initialize Go module
- [x] Create folder structure (cmd/, internal/, migrations/)
- [x] Create `.gitignore`, `.env`, `Makefile`
- [x] `git init` + first commit

#### Phase 2: Docker + Database (Day 2)
- [x] Write `docker-compose.yml` (PostgreSQL)
- [x] Run `docker compose up` — database is live
- [x] Connect to it and verify

#### Phase 3: Database Schema (Day 3)
- [x] Write SQL migration files for all tables:
  - [x] `users`
  - [x] `categories`
  - [x] `menu_items`
  - [x] `tables`
  - [x] `orders`
  - [x] `order_items`
  - [x] `bills`
  - [x] `payments`
- [x] Run migrations — tables created

#### Phase 4: Server + DB Connection (Day 4)
- [x] Write `main.go` — starts Gin server
- [x] Write `config.go` — loads env vars
- [x] Connect to PostgreSQL using pgx
- [x] Add `/api/v1/health` endpoint that pings the DB

#### Phase 5: Verify & Commit (Day 5)
- [x] Test health endpoint with curl/Postman
- [x] Verify all tables exist in DB
- [x] Clean up, document, commit to Git

### Week 2: Menu Management API

#### Phase 1: Category Domain + Repository (Day 1)
- [x] Create `internal/domain/category.go` — domain model
- [x] Create `internal/dto/category_dto.go` — request/response DTOs
- [x] Create `internal/repository/interfaces.go` — repository port (interface)
- [x] Create `internal/repository/category_repo.go` — PostgreSQL implementation

#### Phase 2: Category Service + Handler (Day 2)
- [x] Create `internal/service/category_service.go` — business logic
- [x] Create `internal/handler/category_handler.go` — HTTP handlers
- [x] Wire routes in `internal/router/router.go`
- [x] Test CRUD with Postman (Create, Read, Update, Delete categories)

#### Phase 3: Menu Item Domain + Repository (Day 3)
- [x] Create `internal/domain/menu_item.go` — domain model
- [x] Create `internal/dto/menu_item_dto.go` — request/response DTOs
- [x] Create `internal/repository/menu_item_repo.go` — PostgreSQL implementation

#### Phase 4: Menu Item Service + Handler (Day 4)
- [x] Create `internal/service/menu_item_service.go` — business logic
- [x] Create `internal/handler/menu_item_handler.go` — HTTP handlers
- [x] Wire routes in `internal/router/router.go`
- [x] Test CRUD with Postman (Create, Read, Update, Delete menu items)
- [x] Test filtering menu items by category

#### Phase 5: Seed Data + Verify + Commit (Day 5)
- [x] Create seed SQL script (sample categories + menu items)
- [x] Run seed data
- [x] Verify all endpoints with Postman
- [x] Commit to Git: `feat: complete week 2 - menu management API`

### Week 3: Order Management API

#### Phase 1: Restaurant Table Domain + Repository (Day 1)
- [x] Create `internal/domain/restaurant_table.go` — domain model
- [x] Create `internal/dto/restaurant_table_dto.go` — request/response DTOs
- [x] Add `RestaurantTableRepository` interface to `interfaces.go`
- [x] Create `internal/repository/restaurant_table_repo.go` — PostgreSQL implementation
- [x] Create `internal/service/restaurant_table_service.go` — business logic
- [x] Create `internal/handler/restaurant_table_handler.go` — HTTP handlers
- [x] Wire routes and test CRUD + status update with Postman

#### Phase 2: Order Domain + Repository (Day 2)
- [x] Create `internal/domain/order.go` — domain model (Order + OrderItem)
- [x] Create `internal/dto/order_dto.go` — request/response DTOs
- [x] Add `OrderRepository` interface to `interfaces.go`
- [x] Create `internal/repository/order_repo.go` — PostgreSQL implementation

#### Phase 3: Order Service + Handler (Day 3)
- [x] Create `internal/service/order_service.go` — business logic (create order, add items, update status)
- [x] Create `internal/handler/order_handler.go` — HTTP handlers
- [x] Wire routes in router
- [x] Test create order + add items with Postman

#### Phase 4: Order Status Flow + Item Management (Day 4)
- [x] Implement order status transitions (open → served → billed → paid)
- [x] Add/remove items from an existing order
- [x] Update table status when order is created/completed
- [x] Test full order lifecycle with Postman

#### Phase 5: Verify + Commit (Day 5)
- [x] Test all order endpoints with Postman
- [x] Verify table status changes correctly
- [x] Update PROGRESS.md
- [x] Commit to Git: `feat: complete week 3 - order management API`

### Week 4: Billing & Payments API

#### Phase 1: Bill Domain + Repository (Day 1)
- [x] Create `internal/domain/bill.go` — domain model
- [x] Create `internal/dto/bill_dto.go` — request/response DTOs
- [x] Add `BillRepository` interface to `interfaces.go`
- [x] Create `internal/repository/bill_repo.go` — PostgreSQL implementation

#### Phase 2: Bill Service + Handler (Day 2)
- [x] Create `internal/service/bill_service.go` — business logic:
  - Generate bill from order (calculate subtotal from order items)
  - Tax calculation (configurable tax rate)
  - Discount application (amount or percentage)
  - Bill status management (pending/paid/void)
- [x] Create `internal/handler/bill_handler.go` — HTTP handlers
- [x] Wire routes and test bill generation with Postman

#### Phase 3: Payment Domain + Repository (Day 3)
- [x] Create `internal/domain/payment.go` — domain model
- [x] Create `internal/dto/payment_dto.go` — request/response DTOs
- [x] Add `PaymentRepository` interface to `interfaces.go`
- [x] Create `internal/repository/payment_repo.go` — PostgreSQL implementation

#### Phase 4: Payment Service + Handler (Day 4)
- [x] Create `internal/service/payment_service.go` — business logic:
  - Record payment against a bill
  - Support multiple payment methods (cash/card/upi)
  - Auto-mark bill as paid when full amount received
  - Auto-update order status to paid
- [x] Create `internal/handler/payment_handler.go` — HTTP handlers
- [x] Wire routes and test full billing flow with Postman

#### Phase 5: Verify + Commit (Day 5)
- [x] Test complete flow: order → bill → payment → table freed
- [x] Test edge cases (bill for unpaid order, double payment, void bill)
- [x] Update PROGRESS.md
- [x] Commit to Git: `feat: complete week 4 - billing and payments API`

### Week 5: Authentication & Authorization

#### Phase 1: User Registration + Password Hashing (Day 1)
- [x] Create `internal/service/auth_service.go` — register user with bcrypt password
- [x] Create `internal/handler/auth_handler.go` — register endpoint
- [x] Create `internal/repository/user_repo.go` — user DB operations
- [x] Add `UserRepository` interface to `interfaces.go`
- [x] Wire routes: `POST /api/v1/auth/register`
- [x] Test: create admin, cashier, waiter users

#### Phase 2: JWT Login (Day 2)
- [x] Add JWT token generation to auth service (login with email + password)
- [x] Return JWT token with user info on successful login
- [x] Wire route: `POST /api/v1/auth/login`
- [x] Wire route: `GET /api/v1/auth/me` (get current user from token)
- [x] Test: login → receive token → use token in subsequent requests

#### Phase 3: Auth Middleware (Day 3)
- [x] Create `internal/middleware/auth.go` — JWT verification middleware
- [x] Extract user info from token and set in context
- [x] Protect all routes (except health, login, register)
- [x] Test: requests without token → 401, with valid token → works

#### Phase 4: Role-Based Access Control (Day 4)
- [x] Create `internal/middleware/rbac.go` — role checking middleware
- [x] Define permissions:
  - Admin: everything (manage menu, users, view reports, void bills)
  - Cashier: create orders, generate bills, record payments
  - Waiter: create orders, update order status, view menu
- [x] Apply role restrictions to routes
- [x] Test: waiter can't delete categories, cashier can't register users

#### Phase 5: Verify + Commit (Day 5)
- [x] Test full auth flow: register → login → use token → role restrictions
- [ ] Remove hardcoded user UUID from order creation (use token's user) -> moved to Week 5b, step 7
- [x] Update PROGRESS.md
- [x] Commit to Git: `feat: complete week 5 - JWT auth with role-based access control`

### Week 5b: Backend refactor to the new billing model

Why: the reference POS review showed that creating bills early (then voiding and rebilling)
and taking partial payments over time cause most of our open bugs. See `docs/business-rules.md`.

- [x] Step 1: Write `docs/business-rules.md` (order lifecycle, derived table status, bill, payment, roles)
- [ ] Step 2: Derive table status from orders (migration 013, `PATCH /tables/:id/flags`, no manual occupied/available). Code written, run migration 013 and test in Postman
- [ ] Step 3: Tax category per menu item, `GET /orders/:id/prebill` returning subtotal, CGST, SGST, service charge, discount, round-off, total. Integer paise in code. Unit tests
- [ ] Step 4: Request bill (`billed`), and adding or removing items on a served or billed order reopens it
- [ ] Step 5: Settlement `POST /orders/:id/settle`: payments list must equal the total, one transaction, cash tendered and change, card/UPI reference, sequential invoice number `INV-YYYY-00001`, order becomes `paid`
- [ ] Step 6: Retire bill generate, bill void, bill discount and the partial-payment endpoints
- [ ] Step 7: `created_by` from the login token, order number `ORD-n`, delivery customer fields, discount stored on the order with a reason, cancel reason, cancel from `billed` admin only
- [ ] Step 8: Independent fixes: menu PUT keeps availability when omitted, menu delete returns 409 when ordered, validation errors return 400 not 500 (negative price or capacity, long names), password over 72 bytes
- [ ] Step 9: Go tests for totals and settlement

### Week 6: Frontend — Core Pages

Built story-by-story, phase-by-phase (UI needs visual verification at each step).

#### Story 1: Project Setup + Login
- [x] Phase 1: Scaffold React + Vite + TypeScript in `frontend/`
- [x] Phase 2: Install & configure Tailwind CSS + shadcn/ui
- [x] Phase 3: Set up axios client with JWT interceptor + TanStack Query provider
- [x] Phase 4: Create Auth Context (store token, user, role)
- [ ] Phase 5: Build Login page → call `/auth/login` → store token → redirect (written, browser test pending)

#### Story 2: Layout + Protected Routes
- [ ] Phase 1: App shell (navbar/sidebar)
- [ ] Phase 2: Protected route wrapper (redirect to login if no token)
- [ ] Phase 3: Role-based navigation (hide admin links from waiter/cashier)
- [ ] Phase 4: Logout functionality
- [ ] Phase 5: Home screen: table grid (derived status) and a "needs attention" panel (unpaid bills, open takeaway and delivery orders)

#### Story 3: Menu Management (Admin)
- [ ] Phase 1: Categories list page (TanStack Query)
- [ ] Phase 2: Category create/edit/delete (forms + modals)
- [ ] Phase 3: Menu items list page (filter by category)
- [ ] Phase 4: Menu item create/edit/delete + availability toggle

#### Story 4: POS Screen (Order Creation)
- [ ] Phase 1: Table selection view (grid showing available/occupied/billing/reserved)
- [ ] Phase 2: Menu display (categories + items) for selected order
- [ ] Phase 3: Cart / order builder (add items, quantity, notes)
- [ ] Phase 4: Create order → add items → submit
- [ ] Phase 5: Mark served, request bill, cancel order

#### Story 5: Billing & Payment
- [ ] Phase 1: Pre-bill view (subtotal, CGST, SGST, service charge, discount, round-off, total)
- [ ] Phase 2: Apply discount with a reason
- [ ] Phase 3: Settlement screen (cash keypad with change, card/UPI reference, split payment)
- [ ] Phase 4: Receipt view (printable, 80 mm)

### Week 7: Frontend — Advanced

- [ ] Table management UI
- [ ] Order status dashboard
- [ ] Reports page (daily sales)
- [ ] Receipt PDF generation

### Week 8: Polish & Deploy

- [ ] Docker setup
- [ ] Error handling & validation
- [ ] API documentation (Swagger)
- [ ] Deploy to cloud
- [ ] README & documentation

---

## Project Milestones

| Milestone | Deliverable | Status |
|-----------|-------------|--------|
| M1 | Project setup + DB schema + migrations running | ✅ |
| M2 | Menu CRUD API working (tested via Postman) | ✅ |
| M3 | Order creation + item management working | ✅ |
| M4 | Bill generation + payment recording working | 🔄 being refactored (Week 5b) |
| M5 | JWT auth + role-based access working | ✅ |
| M6 | Frontend POS screen + menu management | ⬜ |
| M7 | Reports + receipts + table management | ⬜ |
| M8 | Dockerized + deployed + documented | ⬜ |

---

## Database Schema Design

```
┌─────────────────┐     ┌─────────────────┐
│   categories    │     │   menu_items    │
├─────────────────┤     ├─────────────────┤
│ id (PK)         │────<│ id (PK)         │
│ name            │     │ category_id (FK)│
│ display_order   │     │ name            │
│ created_at      │     │ price           │
│ updated_at      │     │ is_available    │
└─────────────────┘     │ created_at      │
                        │ updated_at      │
                        └─────────────────┘

┌─────────────────┐     ┌─────────────────┐
│    tables       │     │    orders       │
├─────────────────┤     ├─────────────────┤
│ id (PK)         │────<│ id (PK)         │
│ number          │     │ table_id (FK)   │
│ capacity        │     │ status          │ (open/served/billed/paid)
│ status          │     │ order_type      │ (dine_in/takeaway/delivery)
│ created_at      │     │ created_by (FK) │
└─────────────────┘     │ created_at      │
                        │ updated_at      │
                        └────────┬────────┘
                                 │
                        ┌────────┴────────┐
                        │  order_items    │
                        ├─────────────────┤
                        │ id (PK)         │
                        │ order_id (FK)   │
                        │ menu_item_id(FK)│
                        │ quantity        │
                        │ unit_price      │ (snapshot at order time)
                        │ notes           │ ("extra spicy")
                        │ created_at      │
                        └─────────────────┘

┌─────────────────┐     ┌─────────────────┐
│    bills        │     │   payments      │
├─────────────────┤     ├─────────────────┤
│ id (PK)         │────<│ id (PK)         │
│ order_id (FK)   │     │ bill_id (FK)    │
│ subtotal        │     │ amount          │
│ tax_amount      │     │ method          │ (cash/card/upi)
│ tax_rate        │     │ reference       │ (transaction ID)
│ discount_amount │     │ created_at      │
│ discount_reason │     └─────────────────┘
│ total           │
│ status          │ (pending/paid/void)
│ generated_by(FK)│
│ created_at      │
└─────────────────┘

┌─────────────────┐
│    users        │
├─────────────────┤
│ id (PK)         │
│ name            │
│ email           │
│ password_hash   │
│ role            │ (admin/cashier/waiter)
│ is_active       │
│ created_at      │
│ updated_at      │
└─────────────────┘
```

### Key Design Decisions:

- `unit_price` in `order_items` — snapshot the price at order time (menu prices can change later)
- `status` fields — track lifecycle of orders and bills
- `generated_by` / `created_by` — audit trail (who did what)
- Separate `bills` from `orders` — an order can exist without a bill (still being served)

---

## Backend Folder Structure

```
restobill/
├── cmd/
│   └── server/
│       └── main.go              ← Entry point
├── internal/
│   ├── config/
│   │   └── config.go           ← Load env vars
│   ├── domain/
│   │   ├── category.go         ← Domain models
│   │   ├── menu_item.go
│   │   ├── order.go
│   │   ├── bill.go
│   │   ├── payment.go
│   │   └── user.go
│   ├── dto/
│   │   ├── request.go          ← API request shapes
│   │   └── response.go         ← API response shapes
│   ├── handler/
│   │   ├── category_handler.go ← HTTP handlers
│   │   ├── menu_handler.go
│   │   ├── order_handler.go
│   │   ├── bill_handler.go
│   │   └── auth_handler.go
│   ├── middleware/
│   │   ├── auth.go             ← JWT verification
│   │   └── audit.go            ← Request logging
│   ├── repository/
│   │   ├── interfaces.go       ← Repository contracts
│   │   ├── category_repo.go    ← PostgreSQL implementations
│   │   ├── menu_repo.go
│   │   ├── order_repo.go
│   │   ├── bill_repo.go
│   │   └── user_repo.go
│   ├── service/
│   │   ├── menu_service.go     ← Business logic
│   │   ├── order_service.go
│   │   ├── bill_service.go
│   │   └── auth_service.go
│   └── router/
│       └── router.go           ← Route definitions
├── migrations/
│   ├── 001_create_users.up.sql
│   ├── 001_create_users.down.sql
│   ├── 002_create_categories.up.sql
│   └── ...
├── .env
├── .gitignore
├── Dockerfile
├── docker-compose.yml
├── go.mod
├── go.sum
├── Makefile
└── README.md
```

---

## REST API Design

### Menu Management

```
GET    /api/v1/categories              ← List all categories
POST   /api/v1/categories              ← Create category (admin)
PUT    /api/v1/categories/:id          ← Update category (admin)
DELETE /api/v1/categories/:id          ← Delete category (admin)

GET    /api/v1/menu-items              ← List all items (filter by category)
POST   /api/v1/menu-items              ← Create item (admin)
PUT    /api/v1/menu-items/:id          ← Update item (admin)
PATCH  /api/v1/menu-items/:id/availability ← Toggle available/unavailable
```

### Order Management

```
POST   /api/v1/orders                  ← Create new order
GET    /api/v1/orders                  ← List orders (filter by status/table)
GET    /api/v1/orders/:id              ← Get order details
PUT    /api/v1/orders/:id/items        ← Add/update items in order
PATCH  /api/v1/orders/:id/status       ← Update order status
DELETE /api/v1/orders/:id/items/:itemId ← Remove item from order
```

### Billing

```
POST   /api/v1/bills                   ← Generate bill for an order
GET    /api/v1/bills/:id               ← Get bill details
PATCH  /api/v1/bills/:id/discount      ← Apply discount
POST   /api/v1/bills/:id/payments      ← Record payment
GET    /api/v1/bills/:id/receipt        ← Get printable receipt
```

### Tables

```
GET    /api/v1/tables                  ← List all tables with status
PATCH  /api/v1/tables/:id/status       ← Update table status
```

### Auth

```
POST   /api/v1/auth/login              ← Login, get JWT
POST   /api/v1/auth/register           ← Create user (admin only)
GET    /api/v1/auth/me                 ← Get current user info
```

### Reports

```
GET    /api/v1/reports/daily-sales     ← Today's sales summary
GET    /api/v1/reports/item-sales      ← Item-wise sales
```

---

## Authentication Flow (JWT)

```
1. User sends POST /api/v1/auth/login with {email, password}
2. Server verifies password hash (bcrypt)
3. Server generates JWT token with {user_id, role, exp}
4. Client stores token in localStorage
5. Client sends token in header: Authorization: Bearer <token>
6. Middleware verifies token on every protected request
7. Middleware checks role for admin-only routes
```

### Role-Based Access:

| Role | Can Do |
|------|--------|
| **admin** | Everything — manage menu, users, view reports, void bills |
| **cashier** | Create orders, generate bills, record payments |
| **waiter** | Create orders, update order status, view menu |

---

## Frontend Pages (React)

| Page | Who Uses It | Priority |
|------|-------------|----------|
| Login | Everyone | Week 6 |
| POS Screen (order creation) | Cashier/Waiter | Week 6 |
| Menu Management | Admin | Week 6 |
| Bill/Receipt View | Cashier | Week 6 |
| Table Map | Waiter | Week 7 |
| Order Status Dashboard | Waiter/Kitchen | Week 7 |
| Reports Dashboard | Admin/Manager | Week 7 |
| User Management | Admin | Week 7 |

---

## Docker Setup

```yaml
# docker-compose.yml
services:
  db:
    image: postgres:16
    environment:
      POSTGRES_DB: restobill
      POSTGRES_USER: postgres
      POSTGRES_PASSWORD: postgres
    ports:
      - "5432:5432"
    volumes:
      - pgdata:/var/lib/postgresql/data

  api:
    build: .
    ports:
      - "8080:8080"
    environment:
      DB_HOST: db
      DB_PORT: 5432
      DB_NAME: restobill
      DB_USER: postgres
      DB_PASSWORD: postgres
      JWT_SECRET: your-secret-key
    depends_on:
      - db

volumes:
  pgdata:
```

```dockerfile
# Dockerfile
FROM golang:1.22-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o server ./cmd/server

FROM alpine:3.19
WORKDIR /app
COPY --from=builder /app/server .
COPY migrations ./migrations
EXPOSE 8080
CMD ["./server"]
```

---

## GitHub Workflow & Best Practices

### Branch Strategy

```
main          ← production-ready code
└── develop   ← integration branch
    ├── feature/menu-crud
    ├── feature/order-management
    ├── feature/billing
    └── fix/tax-calculation
```

### Commit Message Convention

```
feat: add menu item CRUD endpoints
fix: correct tax calculation for takeaway orders
docs: add API documentation
refactor: extract bill calculation to service layer
test: add order creation unit tests
chore: update dependencies
```

### PR Workflow

1. Create feature branch from `develop`
2. Make small, focused commits
3. Push and create PR
4. Write description of what changed and why
5. Merge to `develop` → test → merge to `main`

### GitHub Actions CI (`.github/workflows/ci.yml`)

```yaml
name: CI
on: [push, pull_request]
jobs:
  test:
    runs-on: ubuntu-latest
    services:
      postgres:
        image: postgres:16
        env:
          POSTGRES_DB: test_db
          POSTGRES_USER: postgres
          POSTGRES_PASSWORD: postgres
        ports:
          - 5432:5432
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-go@v5
        with:
          go-version: '1.22'
      - run: go test ./...
      - run: go build ./cmd/server
```

---

## How Real Restaurant Billing Systems Work

1. **Waiter** takes order on tablet → creates order linked to table
2. **KOT prints** in kitchen automatically
3. Kitchen prepares food, marks items as ready
4. Waiter serves food, updates order status
5. Customer asks for bill → **cashier generates bill**
6. System calculates: subtotal + tax - discounts = total
7. Customer pays (cash/card/UPI) → payment recorded
8. **Receipt prints** → table freed for next customer
9. End of day → manager checks **daily sales report**

**Key insight:** The order and the bill are separate events. An order can have items added over time (customer orders dessert later). The bill is generated only when the customer asks for it.

---

## How to Make This Resume-Worthy

1. **Clean code** — proper folder structure, interfaces, separation of concerns
2. **Tests** — unit tests for service layer, integration tests for API
3. **Docker** — one command to run everything (`docker compose up`)
4. **Swagger docs** — professional API documentation
5. **CI/CD** — GitHub Actions for build + test on every PR
6. **README** — screenshots, architecture diagram, setup instructions
7. **Real features** — don't just CRUD; add tax logic, discounts, reports, receipts
8. **Security** — JWT auth, role-based access, input validation, SQL injection prevention
9. **Production touches** — graceful shutdown, health checks, structured logging, error handling
10. **Git history** — clean commits, PRs, branches (shows you work professionally)

---

## Recommended Libraries

| Purpose | Library |
|---------|---------|
| Router | `github.com/gin-gonic/gin` |
| Database driver | `github.com/jackc/pgx/v5` |
| Migrations | `github.com/golang-migrate/migrate/v4` |
| JWT | `github.com/golang-jwt/jwt/v5` |
| Validation | `github.com/go-playground/validator/v10` |
| Config | `github.com/joho/godotenv` |
| Logging | `go.uber.org/zap` |
| UUID | `github.com/google/uuid` |
| PDF receipts | `github.com/jung-kurt/gofpdf` |
| Swagger | `github.com/swaggo/gin-swagger` |
| Testing | `github.com/stretchr/testify` |
| Password hashing | `golang.org/x/crypto/bcrypt` |

---

## Scaling to Microservices (Future)

When the monolith grows too large, split along domain boundaries:

```
Monolith → Split into:
├── menu-service        (menu CRUD, categories)
├── order-service       (order lifecycle, KOT)
├── billing-service     (bill generation, payments)
├── auth-service        (login, JWT, user management)
└── reporting-service   (sales reports, analytics)
```

Each gets its own database, communicates via REST or message queues (RabbitMQ/Kafka).

**Don't do this until you have a working monolith.**

---

## Deployment Options

| Option | Best For | Cost | Complexity |
|--------|----------|------|------------|
| **Local network** | Single restaurant, no internet needed | Free | Low |
| **Railway / Render** | Quick deploy, managed infrastructure | Free tier → ~$10-20/mo | Low |
| **VPS (DigitalOcean)** | Good balance of control and simplicity | ~$5-12/mo | Medium |
| **AWS** | Production, scalable, full control | ~$15-50/mo | Medium-High |

**Recommended path:** Build locally → Deploy to Railway/Render for demo → Move to AWS for production.

---

## Insights from Analyzed Projects

### From Tharsis (Go + Chi + PostgreSQL):

- ResourceMetadata pattern (ID, CreatedAt, UpdatedAt, Version) for all models
- Optimistic locking for concurrent order modifications
- Transaction handling via context
- Database migration system (golang-migrate)

### From BlueDrop (Go + Gin + DynamoDB):

- Clean architecture (domain/dto/ports/service)
- Audit logging middleware (track who did what)
- Channel-based async processing
- Custom error handling (`AppError`)
- Domain ↔ DTO conversion pattern
- Graceful shutdown

---

## Quick Reference: Build Order

```
1. docker-compose.yml (PostgreSQL)     ← Get DB running
2. migrations/ (schema)                ← Create tables
3. internal/domain/ (models)           ← Define data structures
4. internal/repository/ (DB access)    ← Talk to database
5. internal/service/ (business logic)  ← Core logic
6. internal/handler/ (HTTP handlers)   ← API endpoints
7. internal/router/ (routes)           ← Wire it all together
8. cmd/server/main.go (entry point)    ← Start the server
9. Test with Postman                   ← Verify everything works
10. Add auth middleware                ← Secure the API
11. Build frontend                     ← React UI
12. Dockerize everything               ← One-command setup
13. Deploy                             ← Go live
```

---

## Next Step

Say **"let's start"** to begin building the RestoBill project from step 1.
