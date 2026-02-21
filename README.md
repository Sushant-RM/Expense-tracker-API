# Expense Tracker API

A Go REST API for tracking shared group expenses and resolving debts through a deterministic settlement algorithm. Built for correctness and clarity over complexity.

---

## Overview

This API allows users to:
- Create named groups with registered members
- Record expenses with arbitrary split configurations
- Query net balances per group member
- Compute a minimal set of settlement transactions

All monetary values are stored as **integer cents** internally to avoid floating-point accumulation errors. The public API accepts and returns decimal dollar amounts.

---

## Architecture

The project follows a layered architecture with strict separation of concerns:

```
cmd/server/main.go         ← Entry point: dependency initialization and routing only
internal/
  models/models.go         ← Shared data structs (no logic)
  database/database.go     ← SQLite connection and schema initialization
  services/                ← Business logic layer (no HTTP concerns)
    user_service.go
    group_service.go        ← Includes balance calculation and group validation
    expense_service.go      ← Includes validation, transaction, and settlement logic
  handlers/                ← HTTP layer (parse → delegate → respond)
    user_handler.go
    group_handler.go
    expense_handler.go
  utils/response.go        ← Shared JSON response helpers
```

No dependency injection framework or interface abstractions are used. The codebase is intentionally straightforward.

---

## Database Schema

| Table | Key Columns | Notes |
| :--- | :--- | :--- |
| `users` | `id`, `name`, `email` | `email` is optional |
| `groups` | `id`, `name` | |
| `group_members` | `group_id`, `user_id` | Composite PK, FK cascade on delete |
| `expenses` | `id`, `group_id`, `payer_id`, `amount` (INTEGER), `description`, `date` | Amount stored in cents |
| `expense_splits` | `expense_id`, `user_id`, `amount` (INTEGER) | Amount stored in cents |

SQLite with foreign key enforcement enabled (`PRAGMA foreign_keys = ON`).

---

## API Reference

### Users

| Method | Path | Description |
| :--- | :--- | :--- |
| POST | `/users` | Create a user |
| GET | `/users` | List all users |
| PUT | `/users/{id}` | Update user name/email |

### Groups

| Method | Path | Description |
| :--- | :--- | :--- |
| POST | `/groups` | Create a group |
| GET | `/groups` | List all groups |
| POST | `/groups/{id}/members` | Add a user to a group |
| GET | `/groups/{id}/balances` | Get net balance per member |
| GET | `/groups/{id}/settlement` | Get minimal settlement transactions |

### Expenses

| Method | Path | Description |
| :--- | :--- | :--- |
| POST | `/expenses` | Create an expense with splits |
| GET | `/expenses` | List all expenses |

#### Expense Creation Payload

```json
{
  "group_id": 1,
  "payer_id": 1,
  "amount": 90.00,
  "description": "Dinner",
  "date": "2026-02-21",
  "splits": [
    { "user_id": 1, "amount": 30.00 },
    { "user_id": 2, "amount": 30.00 },
    { "user_id": 3, "amount": 30.00 }
  ]
}
```

All error responses conform to `{"error": "descriptive message"}` with an appropriate HTTP status code.

---

## Consistency Guarantees

### Atomic Expense Writes
Expense creation uses a `database/sql` transaction. The main expense record and all associated split records are either committed together or rolled back entirely. This prevents partial writes where an expense exists without splits.

```go
tx, _ := db.Begin()
defer tx.Rollback()       // no-op if Commit() succeeds
tx.Exec(insertExpense)
for _, split := range splits {
    tx.Exec(insertSplit)
}
tx.Commit()
```

### Validation Before Persistence
The following validations are enforced **before** the transaction is opened:
1. Total expense amount must be greater than zero.
2. Payer must be a registered member of the group.
3. All split recipients must be registered members of the group.
4. No individual split amount may be negative.
5. The sum of all split amounts must equal the total expense amount (within a 1-cent epsilon for float input).

### Settlement as Derived State
Settlement transactions are **not stored**. They are computed on-demand from the current state of `expenses` and `expense_splits`. This avoids synchronization issues between stored state and derived results. Settlement is pure read + compute.

---

## Settlement Algorithm

The settlement algorithm resolves group balances with the minimum number of transactions using a greedy approach.

**Steps:**
1. Compute `net_balance = total_paid − total_share` for each user. All values are in integer cents.
2. Separate users into **creditors** (balance > 1 cent) and **debtors** (balance < −1 cent).
3. Sort creditors descending by balance; sort debtors ascending (most negative first). Name is used as a tie-breaker for determinism.
4. Greedily match the largest debtor with the largest creditor. Record a transaction for `min(|debtor_balance|, creditor_balance)`. Advance the pointer when a balance is resolved.

**Complexity:**
- **Time**: O(E + S + n log n) — where E is expenses, S is splits, n is members.
- **Space**: O(n) for balance tracking.

The algorithm produces a stable, deterministic output for any given set of inputs.

---

## Design Trade-offs

### Why SQLite?
SQLite was chosen for its zero-configuration setup and portability. It is appropriate for single-process, single-writer workloads. For concurrent write-heavy workloads, a migration to PostgreSQL is straightforward (the queries use standard SQL; only the driver and DSN change).

### Float64 for API Input
The public API accepts `float64` amounts (e.g., `30.50`) for ergonomics. Internally, all values are converted to `int64` cents using `math.Round(amount * 100)` **before** any persistence or arithmetic. This eliminates floating-point accumulation errors during aggregation. The 1-cent epsilon in split validation accounts for the inherent imprecision of the input conversion.

> **Note:** If the input currency has sub-cent precision requirements (e.g., certain foreign exchange scenarios), the conversion factor would need to change (e.g., mill-based integer storage).

### Greedy Algorithm vs. Graph Algorithms
The greedy two-pointer settlement is O(n log n) and minimizes the number of transactions for well-structured inputs. More complex graph-based algorithms (e.g., min-cost flow) can produce fewer transactions in degenerate cases but are significantly harder to reason about and maintain. For group sizes typical in expense-splitting applications (< 50 members), the greedy approach is both correct and sufficient.

---

## Assumptions & Constraints

- A user must be added as a member of a group before they can appear as a payer or split recipient.
- Split amounts are accepted as positive decimal dollars; the API does not support negative splits (e.g., credits within a split).
- All expense amounts and splits are assumed to be in the same implicit currency; multi-currency is not supported.
- The server is single-process; SQLite's write serialization is sufficient given that constraint.
- There is no authentication or authorization layer. All endpoints are unauthenticated.

---

## Scalability Considerations

The current implementation is suitable for development, testing, and small-scale deployments. For production use, the following changes would be necessary:

| Concern | Current State | Recommended Path |
| :--- | :--- | :--- |
| **Database** | SQLite (single-writer) | Migrate to PostgreSQL; driver and DSN change only |
| **Indexes** | None beyond PKs | Add indexes on `expenses.group_id` and `expense_splits.expense_id` |
| **Authentication** | None | Add JWT middleware or an API gateway |
| **Currency precision** | Int64 cents | Already in place; extend to mills if needed |
| **Concurrency** | Single Go process | Stateless handlers; scales horizontally with PG |

---

## Setup

```powershell
# Set portable Go SDK (if not globally installed)
$env:GOROOT = "d:\GoLang\go_sdk"
$env:Path  += ";d:\GoLang\go_sdk\bin"

# Install dependencies
go mod tidy

# Run the server (entry point is cmd/server)
go run ./cmd/server/
```

Server starts on `http://localhost:8080`.

---

## Quick Test Sequence

```powershell
# Create users
curl.exe -X POST http://localhost:8080/users -H "Content-Type: application/json" -d '{\"name\": \"Aarav\"}'
curl.exe -X POST http://localhost:8080/users -H "Content-Type: application/json" -d '{\"name\": \"Vihaan\"}'
curl.exe -X POST http://localhost:8080/users -H "Content-Type: application/json" -d '{\"name\": \"Ishani\"}'

# Create group and add members
curl.exe -X POST http://localhost:8080/groups -H "Content-Type: application/json" -d '{\"name\": \"Trip\"}'
curl.exe -X POST http://localhost:8080/groups/1/members -H "Content-Type: application/json" -d '{\"user_id\": 1}'
curl.exe -X POST http://localhost:8080/groups/1/members -H "Content-Type: application/json" -d '{\"user_id\": 2}'
curl.exe -X POST http://localhost:8080/groups/1/members -H "Content-Type: application/json" -d '{\"user_id\": 3}'

# Record an expense (Aarav paid $90, split equally)
curl.exe -X POST http://localhost:8080/expenses -H "Content-Type: application/json" -d '{\"group_id\": 1, \"payer_id\": 1, \"amount\": 90, \"description\": \"Hotel\", \"date\": \"2026-02-21\", \"splits\": [{\"user_id\": 1, \"amount\": 30}, {\"user_id\": 2, \"amount\": 30}, {\"user_id\": 3, \"amount\": 30}]}'

# Query balances and settlement
curl.exe http://localhost:8080/groups/1/balances
curl.exe http://localhost:8080/groups/1/settlement
```
