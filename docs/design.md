# Expense Tracker API — Technical Design Document

## 1. System Overview

A RESTful HTTP API built in Go for tracking shared group expenses and computing debt settlement transactions. The primary goals are **data integrity**, **correct balance computation**, and **deterministic output**.

The system does not persist settlement results. Settlements are computed on-demand from raw expense and split records, ensuring they are always consistent with the current state of the database.

---

## 2. Architecture

The project follows a strict **layered architecture**:

| Layer | Package | Responsibility |
| :--- | :--- | :--- |
| Entry point | `cmd/server` | Initializes DB, registers all routes |
| Transport | `internal/handlers` | Parse HTTP request, call service, write response |
| Business logic | `internal/services` | Validation, transaction management, settlement algorithm |
| Persistence | `internal/database` | SQLite connection, schema initialization |
| Shared models | `internal/models` | Plain Go structs, no logic |
| Utilities | `internal/utils` | Reusable JSON response helpers |

No dependency injection framework or interface abstractions are used. Each layer calls the next directly. This is an intentional design choice to keep the codebase readable without sacrificing separation of concerns.

---

## 3. Database Schema

All tables are created with `IF NOT EXISTS` on startup. Foreign keys are enforced via `PRAGMA foreign_keys = ON`.

```sql
users          (id INTEGER PK, name TEXT NOT NULL, email TEXT)
groups         (id INTEGER PK, name TEXT NOT NULL)
group_members  (group_id FK, user_id FK, PRIMARY KEY(group_id, user_id))
expenses       (id INTEGER PK, group_id FK, payer_id FK,
                amount INTEGER NOT NULL,   -- stored in cents
                description TEXT, date TEXT)
expense_splits (expense_id FK, user_id FK,
                amount INTEGER NOT NULL,   -- stored in cents
                PRIMARY KEY(expense_id, user_id))
```

### Key Design Decisions
- `amount` is stored as `INTEGER` (cents), not `REAL`. This eliminates floating-point accumulation errors during `SUM` aggregation.
- Cascade deletes are applied on group membership and splits so removing a group cleans up dependent records.

---

## 4. Entity Relationships

| Relationship | Cardinality |
| :--- | :--- |
| User ↔ Group | Many-to-many via `group_members` |
| Group → Expense | One-to-many |
| Expense → Split | One-to-many |
| User → Expense (payer) | One-to-many |
| User → Split (recipient) | One-to-many |

---

## 5. Financial Data Integrity

### 5.1 Integer Cents Storage
All monetary values are stored as `INTEGER` cents. The conversion boundary is in the service layer only:
- **Input**: `int64(math.Round(dollars * 100))` before any DB write.
- **Output**: `float64(cents) / 100.0` after any DB read.

This ensures all SQL `SUM()` operations are exact integer arithmetic, not floating-point approximations.

### 5.2 Pre-Transaction Validation
The following checks are performed **before** a database transaction is opened:

1. `amount > 0` — Total expense amount must be positive.
2. Payer must exist in `group_members` for the given group.
3. Every split recipient must exist in `group_members`.
4. No split amount may be negative.
5. `|sum(splits) − total| ≤ 0.01` — Split sum must match total within one cent epsilon (to handle float64 JSON input rounding).

### 5.3 Atomic Write Transaction
If all validations pass, a single `database/sql` transaction covers:
- `INSERT INTO expenses`
- `INSERT INTO expense_splits` (one row per split)

`defer tx.Rollback()` ensures rollback on any error. `tx.Commit()` is only called if all inserts succeed.

---

## 6. Settlement Algorithm

### 6.1 Computation Steps
1. **Aggregate** `SUM(e.amount)` per user from `expenses` (paid) and `expense_splits` (owed). All values are `int64` cents.
2. Compute `net_balance = paid_cents − owed_cents` per user.
3. Classify: `balance > 1 cent` → creditor; `balance < −1 cent` → debtor. (1-cent threshold avoids treating rounding dust as a real debt.)
4. **Sort** creditors descending by balance; sort debtors ascending (most negative first). Name is used as a tie-breaker for determinism.
5. **Greedy match**: pair the largest debtor with the largest creditor, settle `min(|debtor_balance|, creditor_balance)`, advance pointer when a balance reaches zero.

### 6.2 Complexity
Let `n` = number of group members, `E` = expenses, `S` = splits.

| Phase | Complexity |
| :--- | :--- |
| Balance aggregation (SQL) | O(E + S) |
| Sorting debtors/creditors | O(n log n) |
| Greedy matching | O(n) |
| **Total** | **O(E + S + n log n)** |
| Space | O(n) |

### 6.3 Correctness Guarantee
The total sum of all net balances in a consistent dataset is always zero (every dollar paid is accounted for in a split). The greedy algorithm terminates when all balances are settled within the 1-cent threshold.

---

## 7. Design Trade-offs

### 7.1 SQLite Over PostgreSQL
SQLite requires no external server process, making it appropriate for development and academic demonstration. The queries use only standard SQL with no SQLite-specific extensions. Migration to PostgreSQL requires only a driver and DSN change.

**Limitation**: SQLite serializes all writes. Concurrent write-heavy workloads would require PostgreSQL.

### 7.2 CGO-Free Driver
`modernc.org/sqlite` is a pure Go port of SQLite. It avoids requiring a C compiler (CGO) on the build machine, improving portability. The performance overhead relative to the native `mattn/go-sqlite3` is negligible for this workload.

### 7.3 float64 Input with int64 Storage
The public API accepts `float64` dollar amounts for ergonomics. Internally, values are converted to `int64` cents before any DB operation. This gives the correct compromise: user-facing ergonomics without precision loss in storage or aggregation.

### 7.4 Greedy vs. Optimal Settlement
The greedy algorithm minimizes the number of transactions for typical inputs and runs in O(n log n). A minimum-cost flow algorithm could theoretically produce fewer transactions in edge cases but is significantly more complex to implement, test, and maintain. For group sizes typical in expense-splitting scenarios, the greedy approach is correct and sufficient.

---

## 8. Edge Cases Handled

| Scenario | Handling |
| :--- | :--- |
| No expenses in group | Aggregation returns empty; settlement returns empty array |
| Only one payer, all others owe | n−1 direct transactions generated |
| Partial splits (not all members split every expense) | Correctly excluded from per-expense balance |
| Rounding dust (< 1 cent) | Ignored via threshold in debtor/creditor classification |
| Non-member in a split | Rejected at validation; returns HTTP 400 |
| Non-member as payer | Rejected at validation; returns HTTP 400 |
| Negative split amount | Rejected at validation; returns HTTP 400 |
| Group not found | `GET /groups/{id}/balances` returns HTTP 404 |

---

## 9. API Summary

| Method | Path | Auth | Description |
| :--- | :--- | :--- | :--- |
| POST | `/users` | None | Create user |
| GET | `/users` | None | List users |
| PUT | `/users/{id}` | None | Update user |
| POST | `/groups` | None | Create group |
| GET | `/groups` | None | List groups |
| POST | `/groups/{id}/members` | None | Add member |
| GET | `/groups/{id}/balances` | None | Net balance per member |
| GET | `/groups/{id}/settlement` | None | Minimal settlement transactions |
| POST | `/expenses` | None | Create expense with splits |
| GET | `/expenses` | None | List expenses |

> There is no authentication layer. All endpoints are publicly accessible. This is a known constraint, not an oversight.

---

## 10. Assumptions & Constraints

- A user must be a registered group member before appearing as a payer or split recipient for an expense in that group.
- All amounts are in a single implicit currency. Multi-currency is not supported.
- The server is single-process; SQLite write serialization is sufficient given this constraint.
- Settlement output is stateless and always reflects the current committed state of expenses and splits.
- There is no soft-delete or expense editing. Corrections would require manual DB intervention in the current version.

---

## 11. Not Implemented (Intentional Scope Limits)

The following capabilities are **explicitly out of scope** for this version:

- Authentication / Authorization
- Multi-currency support
- Expense editing or deletion through the API
- Persistent settlement snapshots
- Push notifications or webhooks
- Rate limiting
