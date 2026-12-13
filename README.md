# Personal Management System — Backend

Backend REST API for **Personal Management System (PMS)**, an application designed to help users manage and monitor their personal activities and expenses.

## Overview

Personal Management System provides a centralized platform for managing personal expenses and tracking financial activities.

This repository contains the backend application, built with Go and PostgreSQL using a modular architecture.

## Tech Stack

- **Language:** Go
- **Database:** PostgreSQL
- **API:** REST API
- **Authentication:** JWT (JSON Web Token)

## Architecture

The application uses a layered architecture with separation of concerns:

```text
pms-backend/
├── auth/
│   ├── database/
│   ├── handlers/
│   ├── repositories/
│   └── services/
│
├── expenses/
│   ├── handlers/
│   ├── repositories/
│   └── services/
│
├── main.go
└── go.mod
```

### Layer Responsibilities

| Layer | Responsibility |
|---|---|
| Handler | Handles HTTP requests and responses |
| Service | Contains business logic |
| Repository | Handles database operations |
| Middleware | Handles request authentication |

## Features

### Authentication
- User registration
- User authentication
- JWT-based access token validation
- Protected API endpoints

### Expense Management
- Create expenses
- Retrieve expense records
- Retrieve expense summaries
- User-specific expense data

## Getting Started

### Prerequisites

- Go
- PostgreSQL

### Installation

Clone the repository:

```bash
git clone https://github.com/fauzinashrullah/pms-backend.git
cd pms-backend
```

Install dependencies:

```bash
go mod download
```

### Environment Variables

Configure the required environment variables before running the application.

Example:

```env
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=your_password
DB_NAME=pms
DB_SSLMODE=disable

JWT_SECRET=your_secret_key
```

Adjust the variable names according to your actual configuration.

### Run the Application

```bash
go run .
```

The server will run at:

```text
http://localhost:8080
```

## API Endpoints

All endpoints are organized into two modules: Authentication and Expense Management.

### Authentication

| Method | Endpoint | Description | Authentication |
|---|---|---|---|
| POST | `/auth/register` | Register a new user | No |
| POST | `/auth/login` | Authenticate user | No |
| POST | `/auth/refresh` | Refresh access token | Refresh Token |
| POST | `/auth/logout` | Log out user | Refresh Token |

### Expense Management

All expense endpoints require a valid access token.

| Method | Endpoint | Description |
|---|---|---|
| POST | `/expenses` | Create a new expense |
| GET | `/expenses/{id}` | Retrieve a specific expense |
| GET | `/expenses` | Retrieve expense records |
| PUT | `/expenses/{id}` | Update an existing expense |
| DELETE | `/expenses/{id}` | Delete an expense |
| GET | `/expenses/summary` | Retrieve expense summary |

### Expense Query Parameters

The `GET /expenses` endpoint supports optional query parameters for filtering expense records.

| Parameter | Type | Description |
|---|---|---|
| `startDate` | Date | Filter expenses from a specific date |
| `endDate` | Date | Filter expenses until a specific date |
| `category` | String | Filter expenses by category |

Parameters can be combined to apply multiple filters simultaneously.

**Examples:**

Retrieve all expenses:

```http
GET /expenses
```

Filter by date range:

```http
GET /expenses?startDate=2026-12-01&endDate=2026-12-31
```

Filter by category:

```http
GET /expenses?category=MAKAN
```

Combine multiple filters:

```http
GET /expenses?startDate=2026-12-01&endDate=2026-12-31&category=MAKAN
```

All expense records are scoped to the authenticated user.

## Development

This project is actively developed as part of a personal software engineering portfolio.

The main development focus includes:
- Backend development with Go.
- REST API design.
- Database integration using PostgreSQL.
- Authentication and authorization.
- Modular application architecture.

## License

This project is currently developed for personal and educational purposes.

