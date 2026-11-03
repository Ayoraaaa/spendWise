# 💸 SpendWise

### Personal Finance Management Platform

**Take control of your money. Understand your spending. Build better financial habits.**

<p align="center">
  <img src="https://img.shields.io/badge/Status-In%20Development-orange?style=for-the-badge" />
  <img src="https://img.shields.io/badge/Frontend-Next.js-black?style=for-the-badge&logo=next.js" />
  <img src="https://img.shields.io/badge/Backend-Go-00ADD8?style=for-the-badge&logo=go&logoColor=white" />
  <img src="https://img.shields.io/badge/Database-PostgreSQL-4169E1?style=for-the-badge&logo=postgresql&logoColor=white" />
</p>

---

## 📌 Overview

Managing personal finances can become challenging when transactions, expenses, and budgets are tracked separately.

SpendWise is a full-stack personal finance management web application designed to simplify this process by providing a centralised platform where users can organise financial records, monitor spending patterns, manage budgets, and make more informed financial decisions.

The application aims to provide an interactive dashboard that gives users a clear overview of their financial activities and helps them build better financial habits.

## ✨ Key Features

- 🔐 **User Authentication** – Secure user registration, login, and session management.
- 💰 **Transaction Management** – Record, edit, and delete income and expenses.
- 🏦 **Account Management** – Manage multiple financial accounts such as cash, bank accounts, and savings.
- 🗂️ **Category Management** – Organise transactions using income and expense categories.
- 📊 **Financial Dashboard** – View financial summaries, account balances, and recent transactions.
- 🎯 **Budget Management** – Create and monitor monthly spending budgets.
- 📈 **Spending Analytics** – Visualise expenses and identify spending patterns through interactive charts.
- 🔎 **Transaction Filtering** – Search and filter financial records by date, category, and transaction type.
- 📂 **CSV Import** – Planned functionality to import transaction data from CSV files.

## 🛠️ Technology Stack

| Category | Technologies |
|---|---|
| Frontend | Next.js, TypeScript |
| Backend | Go, Gin |
| Database | PostgreSQL |
| Database Hosting | Neon |
| Database Access | pgx |
| Data Visualisation | Recharts |
| Version Control | Git, GitHub |
| Development Tools | Visual Studio Code |

## 🏗️ System Architecture

SpendWise follows a **Client-Server Architecture** consisting of three main components:

- 🖥️ **Frontend:** Developed using Next.js and TypeScript to provide the user interface and handle user interactions.
- ⚙️ **Backend:** Developed using Go and the Gin framework to process API requests, authentication, validation, and business logic.
- 🗄️ **Database:** PostgreSQL is used to store and manage user information, financial accounts, transactions, categories, and budgets.

The backend follows a **Modular Monolithic Architecture**, where application features are organised into separate modules within a single backend application.

The frontend communicates with the backend through REST APIs, while the backend handles database operations using pgx.

For more details, refer to the [System Architecture Documentation](docs/system-architecture.md).


## 🗺️ Database Entity Relationship Diagram (ERD)

The following diagram illustrates the database structure of SpendWise, including the six main tables and their relationships.

<p align="center">
  <img src="docs/spendwise-database-er-diagram.png" alt="SpendWise Database ER Diagram" width="850" />
</p>

## 📚 Project Documentation

The following documents provide additional information about the design and development of SpendWise:

- 📋 [Project Requirements](docs/requirements.md) – Functional and non-functional requirements, project objectives, and scope.
- 🏛️ [System Architecture](docs/system-architecture.md) – Application architecture, backend modules, technology choices, and system design.
- 🗺️ [Database ER Diagram](docs/Spendwise - Database ER diagram copy.png) – Visual representation of database tables and their relationships.
- 🗃️ [Database Schema](database/schema.sql) – SQL scripts used to create the PostgreSQL database tables.

## 📁 Project Structure

```text
spendwise/
│
├── frontend/
│
├── backend/
│
├── database/
│   └── schema.sql
│
├── docs/
│   ├── requirements.md
│   ├── system-architecture.md
│   └── spendwise-database-er-diagram.png
│
└── README.md
```

## 🚀 Project Status

🟠 **Currently in Development**

The initial project requirements, system architecture, database design, and PostgreSQL database setup have been completed.

Frontend and backend development will continue as part of the implementation process.

## 🔮 Future Improvements

Potential enhancements beyond the initial implementation include:

- 🔁 Recurring transaction management.
- 🏦 Bank account integrations.
- 📊 Advanced financial reports and insights.
- 🤖 Personalised spending recommendations.
- 📱 Mobile application support.
- 📤 Enhanced financial data import and export capabilities.

---

<p align="center">
  Built with 💚 as a full-stack software engineering project.
</p>
