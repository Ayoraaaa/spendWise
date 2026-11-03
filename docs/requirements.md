# SpendWise – System Architecture

## 1. Introduction

SpendWise follows a client-server architecture consisting of a frontend application, backend API and relational database.

## 2. Architecture Components

### 2.1 Frontend

**Technology:** Next.js and TypeScript

Responsible for:
- Displaying the user interface.
- Managing user interactions.
- Displaying financial summaries and analytics.
- Sending API requests to the backend.

### 2.2 Backend

**Technology:** Go and Gin

Responsible for:
- Handling HTTP requests.
- User authentication and authorisation.
- Transaction and budget management.
- Input validation.
- Processing business logic.
- Communicating with the database.

### 2.3 Database

**Technology:** PostgreSQL

Responsible for storing:
- User information.
- Financial accounts.
- Transactions.
- Categories.
- Monthly budgets.
- User sessions.

## 3. Communication Flow

1. The user interacts with the Next.js frontend.
2. The frontend sends an HTTP request to the Go backend.
3. The backend validates the request and processes the business logic.
4. The backend communicates with PostgreSQL when data access is required.
5. The backend returns an appropriate HTTP response.
6. The frontend displays the updated information.

## 4. Architectural Approach

The initial implementation will use a modular monolithic architecture.

Backend functionality will be organised into separate modules while operating as a single application.

## 5. Architecture Diagram

*The system architecture diagram will be added here.*