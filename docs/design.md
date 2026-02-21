# Expense Tracker API: Technical Design Document

## 1. System Overview
The **Expense Tracker API** is a RESTful service designed to manage shared expenses within social or professional groups. The primary objective is to automate the tracking of financial liabilities and provide an optimized settlement path for debt resolution.

The system supports core functionalities including user management, group organization, membership tracking, and granular expense splitting. The defining feature is the **Settlement Engine**, which provides an algorithmically sound method to resolve all debts with minimal transactions.

---

## 2. Architecture Explanation
The application follows a **Layered Architecture** pattern, ensuring strict separation of concerns and improved testability:

1.  **Transport Layer (Router)**: Uses `gorilla/mux` to map HTTP methods and RESTful paths to specific handlers. It handles URL parameter extraction (e.g., `{id}`).
2.  **Handler Layer**: Responsible for JSON de-serialization, request validation, and response formatting. It translates HTTP-specific context into internal service calls.
3.  **Service Layer (Business Logic)**: Contains the core logic of the application. It is decoupled from the transport mechanism, allowing the same logic to be reused for CLI or background tasks. This layer implements the settlement algorithm.
4.  **Database Layer (Persistence)**: Abstraits the database connection using standard SQL interfaces. It uses a pure Go SQLite driver (`modernc.org/sqlite`) to maintain a "CGO-free" environment for maximum portability.

---

## 3. Database Schema Explanation
The persistence layer utilizes five normalized tables to maintain referential integrity:

-   **`users`**: Contains unique user records.
    -   `id` (PK), `name` (NOT NULL), `email` (Optional).
-   **`groups`**: Logical containers for memberships and expenses.
    -   `id` (PK), `name` (NOT NULL).
-   **`group_members`**: Link table defining membership in groups.
    -   `group_id` (FK), `user_id` (FK). Composite PK on both.
-   **`expenses`**: Records of individual payments.
    -   `id` (PK), `group_id` (FK), `payer_id` (FK), `amount`, `description`, `date`.
-   **`expense_splits`**: Granular breakdown of how each expense is divided.
    -   `expense_id` (FK), `user_id` (FK), `amount`. Composite PK on both.

---

## 4. Relationship Explanation
The system's entity relationships are modeled as follows:

-   **User to Group**: *Many-to-Many* relationship facilitated by the `group_members` table.
-   **Group to Expense**: *One-to-Many* relationship; a group contains multiple expenses, but each expense belongs to exactly one group.
-   **User to Expense (Payer)**: *One-to-Many* relationship; a user can be the "payer" for multiple expenses.
-   **Expense to Split**: *One-to-Many* relationship; an expense is broken down into multiple splits (one for each participant sharing the cost).
-   **User to Split**: *One-to-Many* relationship; a user can be involved in multiple expense splits across different groups.

---

## 5. Settlement Algorithm Detailed Explanation
The application employs a **Greedy Settlement Logic** to resolve net balances efficiently.

### Algorithm Flow:
1.  **Aggregation**: Total all payments made by a user and subtract the total of all splits they are responsible for within a specific group.
2.  **Balancing**: Resulting values represent the **Net Balance**.
    -   `Balance > 0`: User is a **Creditor**.
    -   `Balance < 0`: User is a **Debtor**.
    -   `Balance = 0`: User is **Settled**.
3.  **Optimization**: 
    -   Identify the largest debtor (`D_max`) and the largest creditor (`C_max`).
    -   Create a transaction: `D_max pays min(|D_max|, |C_max|) to C_max`.
    -   Update balances and repeat until all net balances are zero.

---

## 6. Algorithmic Complexity
Let `n` be the number of users in the group.

-   **Time Complexity**: 
    -   Aggregation: **O(E + S)** where E is expenses and S is splits.
    -   Matching: **O(n²)** in the current greedy implementation as it scans the collection. This can be optimized to **O(n log n)** by using a Priority Queue (Max-Heap) for both debtors and creditors.
-   **Space Complexity**: **O(n)** to maintain the balance map and list of creditors/debtors during computation.

---

## 7. Design Trade-offs
### Floating Point vs. Integer/Fixed-Point
-   **Selection**: `float64`.
-   **Trade-off**: `float64` provides ease of use with Go's standard JSON and SQL drivers for a demonstration/academic project.
-   **Caveat**: In a production financial system, **Integer Cents** (e.g., storing $10.50 as 1050) is preferred to prevent precision loss during accumulation from floating-point arithmetic.

### Driver: standard `go-sqlite3` vs. `modernc.org/sqlite`
-   **Selection**: `modernc.org/sqlite`.
-   **Trade-off**: Switching to a pure Go driver avoids the requirement for CGO/GCC on the host system. This increases build speed and compatibility at the cost of a slight performance overhead compared to the C implementation.

---

## 8. Edge Cases Considered
-   **Closed-Circuit Debt**: Users who owe each other are resolved into a single net transaction.
-   **Partial Splits**: The system supports scenarios where not all group members are part of every expense.
-   **Floating Point Epsilon**: Comparisons use a small delta (`0.01`) to handle potential rounding issues at the cent level.
-   **Orphaned Members**: Group members with no expenses or splits are correctly ignored by the settlement engine.

---

## 9. Future Scalability Improvements
-   **Indexing**: Adding composite indexes on `payer_id` and `group_id` for O(log N) lookups in high-volume environments.
-   **Batch Processing**: Support for asynchronous settlement generation for large organizations.
-   **Audit Logging**: Implementing a ledger-style table to track all historical balance changes for regulatory compliance.
-   **Caching**: Using Redis to store group balances to avoid repeated expensive SQL joins for frequently viewed groups.
