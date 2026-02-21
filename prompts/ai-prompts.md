# AI Prompt Transparency Log

This document lists the key AI prompts used during the development of the **Go Expense Tracker API**. It provides a record of human-AI collaboration for transparency and educational purposes.

---

## 🏗 Project Initialization
**Original Prompt:**
> "create a go project for expense tracker. users can create expenses, add them to categories and see total."

**Explanation:**
This prompt was used to establish the foundational boilerplate of the API. It defined the core objective and prompted the AI to set up the project structure, including the initial router, service, and database connection.

---

## 📊 Database Schema Generation
**Original Prompt:**
> "Now, I need a relational database schema for users, groups, group members, expenses and expense splits."

**Explanation:**
As the project evolved from a simple single-user tracker to a multi-user group system, this prompt was used to architect a normalized SQL schema. It defined the critical relationships between users, groups, and the splits that form the basis for debt calculation.

---

## 🛠 CRUD Handler Generation
**Original Prompts:**
> - "Refining User Creation Handler... accept only name... return ID."
> - "Write handler for POST /groups that inserts group into groups table."
> - "Write handler for POST /groups/{id}/members to insert user into group_members table."

**Explanation:**
These prompts were used to refine the API's interface. Specifically, they guided the implementation of RESTful endpoints, ensuring consistency in how the system handles entities and responds to the client (e.g., returning database-generated IDs).

---

## 🧮 Settlement Algorithm Implementation
**Original Prompt:**
> "Write a Go function that: Fetches total_paid per user in a group, Fetches total_share per user, Computes net balance, Applies greedy settlement... Returns list of transactions {from, to, amount}. Keep logic readable, no concurrency, no optimization tricks."

**Explanation:**
This prompt was the core "brain" request for the settlement engine. It clearly defined the mathematical steps required to resolve debts and constrained the implementation to ensure readability and maintainability over complex micro-optimizations.

---

## 📝 README Drafting
**Original Prompt:**
> "Generate a professional README.md for this Go Expense Tracker API including: Overview, Architecture, Database Schema, API Endpoints, Settlement Algorithm Explanation, Money Precision Discussion, Future Improvements. Then clean it slightly."

**Explanation:**
Documentation is as important as code. This prompt was used to synthesize the entire project's technical scope into a formal document suitable for users and reviewers, ensuring that all design decisions (like floating-point precision) were openly discussed.
