# Calculator

A full-stack calculator application inspired by the Windows 11 Calculator, built with React, TypeScript, and Go. The application provides a familiar calculator interface while delegating arithmetic operations to a dedicated backend through a REST API.

## Features

- Basic arithmetic operations: addition, subtraction, multiplication, and division.
- Chained calculations with sequential operation handling.
- Decimal number input.
- Real-time expression and current value display.
- Error handling for invalid calculations, division by zero, and server communication failures.
- Clear function to reset the calculator.
- Responsive interface inspired by the Windows 11 Calculator.
- Backend-driven arithmetic operations through a JSON REST API.

## Architecture

The application is divided into two independent components:

```text
calculator/
├── backend/
│   ├── internal/
│   │   ├── api/          # HTTP handlers and request validation
│   │   ├── calculator/   # Arithmetic operations
│   │   └── server/       # HTTP server configuration and lifecycle
│   └── main.go           # Application entry point
│
├── frontend/
│   ├── src/
│   │   ├── App.tsx       # Calculator interface and state management
│   │   └── calculatorApi.ts
│   └── package.json
│
└── README.md
```

### Frontend

The frontend is built with React and TypeScript, using Vite as the development server and build tool.

It manages the calculator interface, user interactions, and application state. Arithmetic operations are sent to the backend through HTTP requests.

During development, Vite proxies `/api` requests to the Go backend running at `http://localhost:8080`.

### Backend

The backend is developed in Go and exposes an HTTP REST API responsible for executing arithmetic operations.

Its responsibilities include:

- Validating incoming requests.
- Executing arithmetic operations.
- Handling division by zero and numeric overflow.
- Returning structured JSON responses.
- Managing HTTP server configuration and graceful shutdown.

## API

### `POST /api/calculate`

Executes an arithmetic operation using two numeric operands.

**Request body:**

```json
{
  "operation": "add",
  "a": 10,
  "b": 5
}
```

**Successful response — `200 OK`:**

```json
{
  "result": 15
}
```

**Supported operations:**

| Operation | Description |
|---|---|
| `add` | Addition |
| `subtract` | Subtraction |
| `multiply` | Multiplication |
| `divide` | Division |

**Error responses:**

| HTTP Status | Description |
|---|---|
| `400 Bad Request` | Invalid JSON, missing fields, invalid operand types, or unsupported operation. |
| `405 Method Not Allowed` | Request method other than POST. |
| `422 Unprocessable Entity` | Division by zero or result outside the supported numeric range. |
| `500 Internal Server Error` | Unexpected internal server error. |

Error responses follow this structure:

```json
{
  "error": "division by zero"
}
```

## Technologies

| Component | Technologies |
|---|---|
| Frontend | React 19, TypeScript 7 |
| Build tool | Vite 8 |
| Frontend testing | Vitest, React Testing Library, jsdom |
| Linting | Oxlint |
| Backend | Go 1.26 |
| API | HTTP REST, JSON |
| Backend testing | Go testing package |

## Getting Started

### Prerequisites

Make sure the following tools are installed:

- Node.js 22.22.2+ (22.x), 24.15+ (24.x), or 26+.
- Go 1.26+.
- npm.

### 1. Clone the repository

```bash
git clone https://github.com/ancleite/calculator.git
cd calculator
```

### 2. Install frontend dependencies

```bash
cd frontend
npm ci
```

### 3. Start the backend

Open a terminal in the project root and run:

```bash
cd backend
go run .
```

The backend starts on port `8080` by default.

To use a different port, set the `PORT` environment variable:

```bash
PORT=9000 go run .
```

### 4. Start the frontend

Open another terminal:

```bash
cd frontend
npm run dev
```

Vite starts the development server and automatically proxies API requests to the backend at `http://localhost:8080`.

Open the local URL displayed by Vite in your browser.

## Testing

The project follows a Test-Driven Development (TDD) approach.

### Backend

From the `backend` directory:

```bash
go test ./...
go vet ./...
```

### Frontend

From the `frontend` directory:

```bash
npm test
```

Run tests in watch mode:

```bash
npm run test:watch
```

Run linting:

```bash
npm run lint
```

Build the frontend for production:

```bash
npm run build
```

## Development Approach

Development followed the Test-Driven Development (TDD) methodology, using the Red-Green-Refactor cycle:

1. **Red:** Write a test describing the expected behavior and verify that it fails for the expected reason.
2. **Green:** Implement the minimum code necessary to make the test pass.
3. **Refactor:** Improve the implementation while keeping all tests passing.

This approach was applied to both frontend and backend development, prioritizing independently testable behavior, clear responsibilities, and maintainable code.

---

Developed as part of a technical assessment.