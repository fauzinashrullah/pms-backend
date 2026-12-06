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

### Query Parameters

```http
GET /expenses?startDate=2026-12-01&endDate=2026-12-31
GET /expenses?category=MAKAN
GET /expenses?startDate=2026-12-01&endDate=2026-12-31&category=MAKAN
```

## 1. Backend Architecture

```text
pms-be/
├── auth/
│   ├── handlers/
│   ├── services/
│   ├── repositories/
│   └── database/
├── expenses/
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