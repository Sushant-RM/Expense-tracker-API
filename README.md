# Expense Tracker API

A lightweight, high-performance Go REST API designed for tracking shared group expenses and calculating optimized debt settlements.

## 🚀 Overview
The **Expense Tracker API** enables users to organize group-based finances, record multi-party expenses with custom splits, and resolve debts using a greedy settlement algorithm. The project is built with a focus on **portability (CGO-free)** and **clean architecture**, making it easy to deploy and maintain.

---

## 🏗 System Architecture
The project follows a modular, layered architecture to maintain a strict separation of concerns:

-   **Router (`main.go`)**: Entry point for initializing dependencies and mapping RESTful routes using `gorilla/mux`.
-   **Handlers (`internal/handlers/`)**: Responsible for HTTP request parsing, input validation, and JSON response normalization.
-   **Services (`internal/services/`)**: The core business logic layer. Contains data models and the settlement engine, decoupled from transport concerns.
-   **Database (`internal/database/`)**: Manages SQLite connections and schema auto-migrations using a pure Go driver (`modernc.org/sqlite`).

This layered structure ensures that core business rules (like settlement logic) are independent of the interface (HTTP), facilitating testability and future optimizations.

---

## 📊 Database Schema
The persistence layer uses a normalized SQLite schema:
- **`users`**: Individual participant profiles (`id`, `name`, `email`).
- **`groups`**: Logical containers for memberships and transactions (`id`, `name`).
- **`group_members`**: Link table for the many-to-many relationship between users and groups.
- **`expenses`**: Records of individual payments within a group (`payer_id`, `amount`, `description`).
- **`expense_splits`**: Granular records of debt shares associated with each expense.

---

## 🛣 API Documentation

### Users & Groups
| Method | Endpoint | Description |
| :--- | :--- | :--- |
| **POST** | `/users` | Create a new user record. |
| **GET** | `/users` | Retrieve all registered users. |
| **PUT** | `/users/{id}` | Update existing user details (e.g., name). |
| **POST** | `/groups` | Initialize a new expense group. |
| **GET** | `/groups` | List all active groups. |
| **POST** | `/groups/{id}/members` | Add a specific user to a group. |

### Expenses & Settlements
| Method | Endpoint | Description |
| :--- | :--- | :--- |
| **POST** | `/expenses` | Record a new expense with a nested `splits` array. |
| **GET** | `/expenses` | List all expense records. |
| **GET** | `/groups/{id}/settlement` | Generate a list of transactions to resolve all group debts. |

---

## 🧮 Settlement Logic
The debt resolution engine employs a **Greedy Algorithm** to minimize the number of transactions:

1.  **Net Balance**: Calculates `(Total Paid) - (Total Share)` for every member in the group.
2.  **Matching**: Segregates users into **Debtors** and **Creditors**.
3.  **Optimization**: Progressively matches the largest debtor with the largest creditor to generate optimal transactions until all balances are resolved.

### Algorithmic Complexity
-   **Time**: **O(n²)** worst-case in the current implementation (can be optimized to O(n log n) with a Priority Queue).
-   **Space**: **O(n)** to track transient balances, where `n` is the number of group members.

---

## 💰 Money Precision
This implementation uses **`float64`** for representing currency. 

> [!CAUTION]
> In production environments, floating-point arithmetic can introduce rounding errors over time. It is recommended to use **fixed-point arithmetic** or store values as **integer cents** (e.g., $1.00 = 100) for absolute financial accuracy.

---

## 🧪 Quick Start & Testing

### 1. Installation
```powershell
# Configure Portable Go SDK
$env:GOROOT = "d:\GoLang\go_sdk"
$env:Path += ";d:\GoLang\go_sdk\bin"

# Initialize dependencies & run
go mod tidy
go run main.go
```

### 2. Manual Verification (PowerShell)
```powershell
# Create localized test users
curl.exe -X POST http://localhost:8080/users -H "Content-Type: application/json" -d '{\"name\": \"Aarav\"}'
curl.exe -X POST http://localhost:8080/users -H "Content-Type: application/json" -d '{\"name\": \"Vihaan\"}'

# Create a group and add members (Alice is User 1, Bob is User 2)
curl.exe -X POST http://localhost:8080/groups -H "Content-Type: application/json" -d '{\"name\": \"Travel\"}'
curl.exe -X POST http://localhost:8080/groups/1/members -H "Content-Type: application/json" -d '{\"user_id\": 1}'
curl.exe -X POST http://localhost:8080/groups/1/members -H "Content-Type: application/json" -d '{\"user_id\": 2}'

# Record a split expense (Aarav paid $50, shared equally with Vihaan)
curl.exe -X POST http://localhost:8080/expenses -H "Content-Type: application/json" -d '{\"group_id\": 1, \"payer_id\": 1, \"amount\": 50, \"description\": \"Dinner\", \"date\": \"2026-02-21\", \"splits\": [{\"user_id\": 1, \"amount\": 25}, {\"user_id\": 2, \"amount\": 25}]}'

# Get Settlement Result
curl.exe http://localhost:8080/groups/1/settlement
```
