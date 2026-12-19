# Calculator

Full-stack calculator: React + TypeScript (Vite) frontend and Go backend, communicating through a JSON REST API.

## Requirements

- Node.js 22.22.2+ (22.x), 24.15+ (24.x) or 26+
- Go 1.26+

## Frontend

```sh
cd frontend
npm ci
npm run dev         # development server; proxies /api to http://localhost:8080
npm test            # run tests once
npm run test:watch  # run tests in watch mode
npm run build       # type-check and build
npm run lint
```

Start the backend before using the app in the development server.

## Backend

```sh
cd backend
go test ./...
go vet ./...
go run .            # starts the server on $PORT (default 8080)
```

## Workflow

TDD: write the test, run it and check it fails for the expected reason, implement, then refactor.
