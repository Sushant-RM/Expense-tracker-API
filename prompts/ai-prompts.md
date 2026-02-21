# AI Prompt Transparency Log

This document records the key prompts used during the development of the **Go Expense Tracker API**. It is intended to provide an honest account of human-AI collaboration throughout the project lifecycle.

Each entry includes the original prompt (verbatim or closely paraphrased) and a short explanation of its purpose and outcome.

---

## Phase 1 — Project Initialization

**Prompt:**
> "Create a Go project for expense tracker. Users can create expenses, add them to categories and see total."

**Purpose:** Established the initial project scaffold, module setup (`go mod init`), and basic project layout.

---

## Phase 2 — Relational Schema Design

**Prompt:**
> "Now, I need a relational database schema for users, groups, group members, expenses and expense splits."

**Purpose:** Drove the design of the five-table normalized schema. The AI produced the initial `CREATE TABLE` statements which were then refined to include foreign key constraints and cascade deletes.

---

## Phase 3 — CRUD Handler Implementation

**Prompts:**
> "Refine the user creation handler — accept only name, return just the ID."
> "Write handler for POST /groups that inserts a group and returns the ID."
> "Write handler for POST /groups/{id}/members using a path parameter for group ID."

**Purpose:** Guided iterative refinement of the HTTP handlers to follow RESTful conventions. Resulted in clean separation of JSON decoding, service calls, and response formatting.

---

## Phase 4 — Settlement Algorithm

**Prompt:**
> "Write a Go function that: fetches total_paid per user in a group, fetches total_share per user, computes net balance, applies greedy settlement algorithm, and returns list of transactions {from, to, amount}. Keep logic readable, no concurrency, no optimization tricks."

**Purpose:** Produced the initial `GetSettlements` function. The explicit constraints ("no concurrency, no optimization tricks") ensured the output was readable and maintainable rather than over-engineered.

---

## Phase 5 — CGO-Free SQLite Driver

**Prompt:**
> "Switch from mattn/go-sqlite3 to a CGO-free SQLite driver. Fix the driver name and connection string."

**Purpose:** Resolved build failures caused by the absence of GCC. The switch to `modernc.org/sqlite` made the project portable across Windows without a C toolchain.

---

## Phase 6 — Input Validation

**Prompt:**
> "Improve the expense creation handler with strict financial validation: verify payer is a group member, verify all split users belong to the group, ensure no split amount is negative, ensure sum of splits equals total, reject zero/negative totals. Return HTTP 400 with structured JSON error on failure."

**Purpose:** Added pre-transaction validation to the service layer. This was a deliberate architectural choice — validating before opening the database transaction avoids unnecessary lock acquisition on bad input.

---

## Phase 7 — Integer Cents Refactor

**Prompt:**
> "Refactor to store monetary values as integer cents instead of float64. Update schema to INTEGER, convert on write (×100), convert on read (÷100), ensure settlement uses integer arithmetic."

**Purpose:** Eliminated floating-point accumulation errors in SQL `SUM` aggregations. The conversion boundary was moved entirely to the service layer; the public API surface remained unchanged (decimal dollar amounts).

---

## Phase 8 — Structural Refactor

**Prompt:**
> "Refactor into an industry-standard Go project structure: cmd/server/main.go, internal/models, internal/handlers, internal/services, internal/utils. Move models out of service files. Create reusable JSON response helpers. Keep it simple — no DI, no interfaces."

**Purpose:** Reorganized the project to follow the idiomatic Go `cmd/internal` layout. This resulted in clear package boundaries and eliminated the problem of model types being defined inside service files.

---

## Phase 9 — Settlement Algorithm Enhancement

**Prompt:**
> "Improve the settlement algorithm: sort creditors by highest positive balance first, sort debtors by largest negative balance first, perform greedy matching, return deterministic and stable output."

**Purpose:** Made the settlement output deterministic across runs. Previously, Go map iteration order could produce different orderings. Sorting creditors and debtors before matching ensures stable results and yields the most efficient greedy pairings.

---

## Phase 10 — New Balances Endpoint

**Prompt:**
> "Add GET /groups/{id}/balances: calculate net balance per user, return structured JSON array, return 404 if group does not exist."

**Purpose:** Added a dedicated endpoint for querying raw balances without computing full settlement transactions. Reused the paid/share aggregation logic from the settlement service. A `GroupExists()` helper was added to provide proper 404 responses.

---

## Phase 11 — Documentation Refinement

**Prompts:**
> "Rewrite README.md for engineering-level review. Remove marketing language. Add Consistency Guarantees, Design Trade-offs, Assumptions & Constraints, and Scalability Considerations sections."

> "Perform a submission compliance audit. Identify missing requirements. Update design.md to accurately reflect implementation. Update ai-prompts.md with the full development history."

**Purpose:** Ensured documentation accurately reflects the implemented system without exaggeration. The compliance audit corrected inaccuracies in the earlier design document (e.g., the complexity analysis now reflects the O(n log n) sort-based implementation, not the original O(n²) scan).
