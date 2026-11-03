# SpendWise – System Architecture

**Project:** SpendWise  
**Architecture Style:** Client-Server Architecture  
**Backend Design:** Modular Monolith  
**Frontend:** Next.js with TypeScript  
**Backend:** Go with Gin  
**Database:** PostgreSQL  
**Database Hosting:** Neon

---

## 1. Introduction

SpendWise follows a client-server architecture consisting of three main components:

1. **Frontend Application** – Provides the user interface through which users manage their finances.
2. **Backend API** – Handles application logic, authentication, data processing, and communication with the database.
3. **Database** – Stores user information, financial accounts, transactions, categories, and budgets.

The frontend communicates with the backend through REST API requests. The backend processes these requests and interacts with the PostgreSQL database to retrieve or update information.

## 2. Architecture Overview

The application follows a three-layer client-server structure.

### 2.1 Frontend Layer

The frontend is developed using Next.js and TypeScript.

Responsibilities include:

- User registration and login interfaces.
- Interactive financial dashboard.
- Income and expense management.
- Account management.
- Budget creation and tracking.
- Financial analytics and visualisations.
- Transaction search and filtering.

Recharts will be used to display financial information through charts and graphs.

### 2.2 Backend Layer

The backend is developed using Go and the Gin web framework.

It follows a modular monolithic design, where different application features are organised into separate modules within a single backend application.

Main modules include:

- Authentication Module
- User Module
- Account Module
- Category Module
- Transaction Module
- Budget Module
- Analytics Module

The backend is responsible for:

- Processing REST API requests.
- Validating user input.
- Applying business rules.
- Managing authentication and user sessions.
- Performing database operations.
- Calculating financial summaries and budget progress.
- Returning structured API responses.

The pgx library will be used to communicate with PostgreSQL.

### 2.3 Database Layer

PostgreSQL is used as the relational database, hosted through Neon.

The database stores the application's persistent information using six main tables:

1. Users
2. Sessions
3. Accounts
4. Categories
5. Transactions
6. Budgets

Primary keys and foreign keys establish relationships between the tables and maintain data consistency.

## 3. Architecture Diagram

The overall communication flow is:

User → Next.js Frontend → Go/Gin REST API → PostgreSQL Database

The backend processes requests and returns responses to the frontend, which updates the user interface.

## 4. Database Design

The database follows a relational data model.

- A user can have multiple financial accounts.
- A user can have multiple categories.
- A user can record multiple transactions.
- Transactions are associated with an account and a category.
- A user can create multiple budgets.
- Sessions are associated with registered users.

The Entity Relationship Diagram (ERD) is maintained separately in the `docs` directory.

## 5. Authentication and Security

SpendWise will use server-managed sessions with secure cookies for authentication.

Security considerations include:

- Passwords will be stored as secure password hashes rather than plain text.
- Session tokens will be securely generated and stored as hashes.
- Secure and HTTP-only cookies will be used for session management.
- Backend endpoints will validate authenticated users.
- Users will only be allowed to access their own financial records.
- Input validation will be performed before database operations.
- Database credentials will be stored in environment variables and excluded from version control.

## 6. Technology Stack

| Component | Technology |
|---|---|
| Frontend | Next.js |
| Programming Language | TypeScript |
| Backend | Go |
| Backend Framework | Gin |
| Database | PostgreSQL |
| Database Hosting | Neon |
| Database Driver | pgx |
| Charts | Recharts |
| Version Control | Git and GitHub |

## 7. Future Improvements

Potential enhancements beyond the initial MVP include:

- Recurring transaction management.
- Bank integration.
- Advanced financial insights.
- Automated spending recommendations.
- Additional reporting features.

These enhancements are outside the initial implementation scope.