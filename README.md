# Calculator

A full-stack calculator application inspired by the Windows 11 Calculator, built with React, TypeScript, and Go. The application provides a familiar calculator interface while delegating arithmetic operations to a dedicated backend through a REST API.

## Features

- Basic arithmetic operations: addition, subtraction, multiplication, and division.
- Advanced operations: exponentiation, square root, and percentage.
- Chained calculations with sequential operation handling.
- Decimal number input.
- Real-time expression and current value display.
- Error handling for invalid calculations, division by zero, and server communication failures.
- Clear function to reset the calculator.
- Responsive interface inspired by the Windows 11 Calculator.
- Backend-driven arithmetic operations through a JSON REST API.
- Docker Compose setup to run the whole application with a single command.

## Architecture

The application is divided into two independent components:

```text
calculator/
├── backend/
│   ├── internal/
│   │   ├── api/          # HTTP handlers and request validation
│   │   ├── calculator/   # Arithmetic operations
│   │   └── server/       # HTTP server configuration and lifecycle
│   ├── Dockerfile
│   └── main.go           # Application entry point
│
├── frontend/
│   ├── src/
│   │   ├── App.tsx       # Calculator interface and state management
│   │   └── calculatorApi.ts
│   ├── Dockerfile
│   ├── nginx.conf        # Serves the build and proxies /api to the backend
│   └── package.json
│
├── docs/coverage/        # Snapshot of the coverage reports
├── docker-compose.yml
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

Executes an arithmetic operation on one or two numeric operands.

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

| Operation | Operands | Description |
|---|---|---|
| `add` | `a`, `b` | Addition: `a + b` |
| `subtract` | `a`, `b` | Subtraction: `a - b` |
| `multiply` | `a`, `b` | Multiplication: `a × b` |
| `divide` | `a`, `b` | Division: `a ÷ b` |
| `power` | `a`, `b` | Exponentiation: `a` raised to the power of `b` |
| `percent` | `a`, `b` | `b` percent of `a`: `a × b ÷ 100` |
| `sqrt` | `a` | Square root of `a`. This operation takes a single number, so `b` is not needed (and is ignored if sent). |

**Error responses:**

| HTTP Status | Description |
|---|---|
| `400 Bad Request` | Invalid JSON, missing fields, invalid operand types, or unsupported operation. |
| `405 Method Not Allowed` | Request method other than POST. |
| `422 Unprocessable Entity` | The calculation cannot be done: division by zero (including `0` to a negative power), an undefined result (such as the square root of a negative number), or a result outside the supported numeric range. |
| `500 Internal Server Error` | Unexpected internal server error. |

Error responses follow this structure:

```json
{
  "error": "division by zero"
}
```

### Examples of API calls

The examples assume the backend is running at `http://localhost:8080`. They use `curl` (macOS, Linux, or Git Bash on Windows). With Docker Compose, the same URL works, and the frontend address `http://localhost:3000` accepts the same `/api` path.

**Addition:**

```bash
curl -X POST http://localhost:8080/api/calculate \
  -H "Content-Type: application/json" \
  -d '{"operation":"add","a":10,"b":5}'
```

```json
{"result":15}
```

**Subtraction, multiplication, and division:**

```bash
curl -X POST http://localhost:8080/api/calculate -H "Content-Type: application/json" -d '{"operation":"subtract","a":10,"b":5}'
# {"result":5}

curl -X POST http://localhost:8080/api/calculate -H "Content-Type: application/json" -d '{"operation":"multiply","a":10,"b":5}'
# {"result":50}

curl -X POST http://localhost:8080/api/calculate -H "Content-Type: application/json" -d '{"operation":"divide","a":10,"b":4}'
# {"result":2.5}
```

**Decimals (results are rounded to 16 significant digits):**

```bash
curl -X POST http://localhost:8080/api/calculate -H "Content-Type: application/json" -d '{"operation":"add","a":0.1,"b":0.2}'
# {"result":0.3}
```

**Advanced operations:**

```bash
curl -X POST http://localhost:8080/api/calculate -H "Content-Type: application/json" -d '{"operation":"power","a":2,"b":10}'
# {"result":1024}

curl -X POST http://localhost:8080/api/calculate -H "Content-Type: application/json" -d '{"operation":"percent","a":200,"b":10}'
# {"result":20}

# The square root takes a single number
curl -X POST http://localhost:8080/api/calculate -H "Content-Type: application/json" -d '{"operation":"sqrt","a":16}'
# {"result":4}
```

**Division by zero (`422`):**

```bash
curl -i -X POST http://localhost:8080/api/calculate \
  -H "Content-Type: application/json" \
  -d '{"operation":"divide","a":10,"b":0}'
```

```text
HTTP/1.1 422 Unprocessable Entity
Content-Type: application/json
...

{"error":"division by zero"}
```

**Unsupported operation (`400`):**

```bash
curl -i -X POST http://localhost:8080/api/calculate \
  -H "Content-Type: application/json" \
  -d '{"operation":"modulo","a":10,"b":3}'
```

```text
HTTP/1.1 400 Bad Request
Content-Type: application/json
...

{"error":"operation must be one of: add, subtract, multiply, divide, power, percent, sqrt"}
```

**Square root of a negative number (`422`):**

```bash
curl -X POST http://localhost:8080/api/calculate -H "Content-Type: application/json" -d '{"operation":"sqrt","a":-4}'
# {"error":"result is undefined"}
```

**Missing field (`400`):**

```bash
curl -X POST http://localhost:8080/api/calculate -H "Content-Type: application/json" -d '{"operation":"add","a":1}'
# {"error":"operation, a and b are required"}
```

**Unsupported method (`405`):**

```bash
curl -i http://localhost:8080/api/calculate
```

```text
HTTP/1.1 405 Method Not Allowed
Allow: POST
Content-Type: application/json
...

{"error":"method not allowed"}
```

**Windows PowerShell** (a successful call):

```powershell
Invoke-RestMethod -Method Post -Uri http://localhost:8080/api/calculate -ContentType "application/json" -Body '{"operation":"add","a":10,"b":5}'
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
| Coverage | Go cover, Vitest with V8 coverage |
| Containers | Docker Compose, nginx |

## Getting Started

### Prerequisites

Make sure the following tools are installed:

- Node.js 22.22.2+ (22.x), 24.15+ (24.x), or 26+.
- Go 1.26+.
- npm.
- Docker with Compose (optional, only to run the application with containers).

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

### 4. Start the frontend

Open another terminal:

```bash
cd frontend
npm run dev
```

Vite starts the development server and automatically proxies API requests to the backend at `http://localhost:8080`.

Open the local URL displayed by Vite in your browser.

### Running with Docker

As an alternative to the steps above, Docker Compose builds and runs both services. No local Node.js or Go installation is needed. From the project root:

```bash
docker compose up --build
```

- Calculator: http://localhost:3000
- Backend API: http://localhost:8080

In this setup, nginx serves the frontend and forwards `/api` requests to the backend container. To stop it, press `Ctrl+C` or run `docker compose down`; the backend shuts down gracefully when it receives the stop signal.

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

### Coverage

Backend, from the `backend` directory:

```bash
go test -coverprofile=coverage.out ./...
go tool cover -func=coverage.out                     # summary per function
go tool cover -html=coverage.out -o coverage.html    # HTML report
```

Frontend, from the `frontend` directory:

```bash
npm run test:coverage
```

This prints a summary and writes an HTML report to `frontend/coverage/index.html`.

A snapshot of both reports, generated on 2026-12-21, is available in [`docs/coverage`](docs/coverage). Open `docs/coverage/backend.html` and `docs/coverage/frontend/index.html` in a browser, or read the `*-summary.txt` files.

| Component | Statements | Branches | Functions | Lines |
|---|---|---|---|---|
| Backend (all packages) | 98.1% | — | — | — |
| Frontend | 97.46% | 90.38% | 100% | 98.64% |

Backend by package: `calculator` 100%, `main` 100%, `api` 98.0%, `server` 94.4%. The frontend entry point (`main.tsx`) only mounts the application and is excluded from the report. The remaining uncovered lines are defensive branches that the current code cannot reach, such as the fallback `500` response in the API or the `calculating` case in a state switch.

## Design Decisions and Assumptions

### API

- **One endpoint for all operations.** `POST /api/calculate` receives the operation name in the request body, instead of one route per operation. Validation, the error format, and the contract live in one place, and a new operation does not add a route.
- **Strict validation.** `operation` and `a` are always required, and so is `b` for every operation except `sqrt`, which works on a single number. Operands must be JSON numbers (numeric strings are rejected), and `0` is a valid operand.
- **`400` versus `422`.** `400` means the request itself is malformed or invalid. `422` means the request is valid but the calculation cannot be done, such as division by zero or a result outside the supported range.
- **Uniform errors.** Every error is `{"error": "message"}`. The messages are fixed texts that do not expose internal details.
- **Numeric rules.** Calculations use `float64`. Results are rounded to 16 significant digits, so `0.1 + 0.2` returns `0.3`. Negative zero is returned as `0`, and a result that is infinite or not a number is reported as out of range.
- **Advanced operations.** `0` to the power of `0` is `1`, and `0` to a negative power is a division by zero. A result with no real value (the square root of a negative number, or a negative base with a fractional exponent) is reported as `result is undefined` with status `422`.
- **Percentage is plain arithmetic.** `percent(a, b)` is `a × b ÷ 100`, computed by the backend. Deciding which number is the base is part of the calculator behavior, handled by the frontend (see below).

### Responsibilities

- **The backend is the only place where arithmetic happens.** The frontend never calculates: it displays what the API returns. In a chained calculation, the result returned by the backend becomes the first operand of the next request.
- **Layered backend.** `calculator` holds the arithmetic and knows nothing about HTTP. `api` parses and validates requests and calls `calculator`. `server` configures timeouts and graceful shutdown. `main` only wires these pieces together.

### Calculator behavior

- **Left-to-right evaluation**, like the standard mode of the Windows Calculator, without operator precedence: `10 + 5 × 2` results in `30`. When an operator is pressed after the second number, the pending operation is sent to the backend and the display shows the running result.
- **Errors are recoverable.** The display shows the backend's message (or a message for network failures and unexpected responses). Entering a digit starts a new calculation, and Clear resets the calculator.
- **Power (`xʸ`)** is a binary operator shown as `^` in the expression, and it takes part in left-to-right chains like the others.
- **Square root (`√`) and percent (`%`)** act on the number on the display and keep the pending operation, as in the Windows Calculator: `9 + 16 √ =` is `9 + √(16)`, which results in `13`. Pressing them again, or an operator, continues from the new value.
- **Percent follows the Windows Calculator.** After `+` or `−` it is a percentage of the first number (`200 + 10 %` becomes `200 + 20`). After `×`, `÷`, or `^` it is the number divided by 100 (`50 × 10 %` becomes `50 × 0.1`). With no operation pending it is `0`.
- **Buttons are disabled while a request is in progress**, which prevents duplicate requests.

### Development and deployment

- **Same `/api` path everywhere.** The frontend always calls the relative path `/api`. In development, Vite proxies it to `http://localhost:8080`. In Docker, nginx does the same for the backend container, so no CORS configuration is needed.
- **Docker.** The backend is compiled into a minimal image, and the frontend is built and served by nginx.

### Scope

- **Not implemented**, to prioritize correctness and clarity: keyboard input, memory functions, history, and other keys of the Windows Calculator (such as ± and 1/x). Adding an operation requires a function in `calculator`, an entry in the operation tables of `api`, and a key in the interface, each with tests.
- **Known limitation.** The interface does not limit the number of digits typed. A number beyond the `float64` range (about 308 digits) ends in an error message instead of being prevented.
- **Assumptions.** Single-user use, a stateless backend without persistence, and no authentication.

## Development Approach

Development followed the Test-Driven Development (TDD) methodology, using the Red-Green-Refactor cycle:

1. **Red:** Write a test describing the expected behavior and verify that it fails for the expected reason.
2. **Green:** Implement the minimum code necessary to make the test pass.
3. **Refactor:** Improve the implementation while keeping all tests passing.

This approach was applied to both frontend and backend development, prioritizing independently testable behavior, clear responsibilities, and maintainable code.

---

Developed as part of a technical assessment.
