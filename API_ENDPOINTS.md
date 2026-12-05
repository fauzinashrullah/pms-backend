# PMS Backend — API Endpoints

## 1. Authentication

Base path: `/auth`

| Method | Endpoint | Description |
|---|---|---|
| POST | `/auth/register` | Register a new user |
| POST | `/auth/login` | Login |
| POST | `/auth/refresh` | Refresh access token |
| POST | `/auth/logout` | Logout |

## 2. Expenses

Base path: `/expenses`

| Method | Endpoint | Description |
|---|---|---|
| POST | `/expenses` | Create expense |
| GET | `/expenses` | Get expense list |
| GET | `/expenses/{id}` | Get expense detail |
| PUT | `/expenses/{id}` | Update expense |
| DELETE | `/expenses/{id}` | Delete expense |
| GET | `/expenses/summary` | Get expense summary |
| GET | `/expenses/statistics` | Get expense statistics |

### Query Parameters

```http
GET /expenses?start_date=2026-12-01&end_date=2026-12-31
GET /expenses?category=MAKAN
GET /expenses?limit=20&offset=0
GET /expenses?sort=date&order=desc
```

### Summary

```http
GET /expenses/summary?month=12&year=2026
```

## 4. Categories

Base path: `/categories`

| Method | Endpoint | Description |
|---|---|---|
| POST | `/categories` | Create category |
| GET | `/categories` | Get category list |
| GET | `/categories/{id}` | Get category detail |
| PATCH | `/categories/{id}` | Update category |
| DELETE | `/categories/{id}` | Delete category |

## 5. Incomes

Base path: `/incomes`

| Method | Endpoint | Description |
|---|---|---|
| POST | `/incomes` | Create income |
| GET | `/incomes` | Get income list |
| GET | `/incomes/{id}` | Get income detail |
| PATCH | `/incomes/{id}` | Update income |
| DELETE | `/incomes/{id}` | Delete income |
| GET | `/incomes/summary` | Get income summary |

## 6. Budgets

Base path: `/budgets`

| Method | Endpoint | Description |
|---|---|---|
| POST | `/budgets` | Create budget |
| GET | `/budgets` | Get budget list |
| GET | `/budgets/{id}` | Get budget detail |
| PATCH | `/budgets/{id}` | Update budget |
| DELETE | `/budgets/{id}` | Delete budget |
| GET | `/budgets/{id}/progress` | Get budget progress |

## 7. Tasks

Base path: `/tasks`

| Method | Endpoint | Description |
|---|---|---|
| POST | `/tasks` | Create task |
| GET | `/tasks` | Get task list |
| GET | `/tasks/{id}` | Get task detail |
| PATCH | `/tasks/{id}` | Update task |
| DELETE | `/tasks/{id}` | Delete task |
| PATCH | `/tasks/{id}/complete` | Complete task |
| PATCH | `/tasks/{id}/cancel` | Cancel task |

### Task Status

- `PENDING`
- `IN_PROGRESS`
- `COMPLETED`
- `CANCELLED`

## 8. Development Priority

| Priority | Module | Status |
|---|---|---|
| 1 | Authentication | In Progress |
| 2 | Expenses CRUD | In Progress |
| 3 | Categories | Planned |
| 4 | Incomes | Planned |
| 5 | Budgets | Planned |
| 6 | Tasks | Planned |
| 7 | Statistics | Planned |

## 9. Backend Architecture

```text
pms-be/
├── auth/
│   ├── handlers/
│   ├── services/
│   ├── repositories/
│   └── database/
├── users/
├── expenses/
├── categories/
├── incomes/
├── budgets/
├── tasks/
├── middleware/
├── config/
└── main.go
```

### Architecture Rules

- Use Handler → Service → Repository architecture.
- Use interface-based dependency injection.
- Keep each module's responsibilities separate.
- Use middleware for authentication.
- Every user-owned resource must be scoped by `user_id`.
- Validate request payloads before processing.
- Use consistent HTTP status codes and error responses.
- Use pagination for collection endpoints.
- Use database transactions when multiple related writes must succeed together.