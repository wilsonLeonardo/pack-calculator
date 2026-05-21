# Pack Calculator

Calculates the optimal number of packs needed to fulfil an order, following these rules:

1. Only whole packs can be sent.
2. Send the least number of items possible (≥ order).
3. Send as few packs as possible (secondary to rule 2).

## Stack

- **Backend:** Go 1.26.3, Redis
- **Frontend:** Next.js 16.2.6, TypeScript, Tailwind CSS
- **Infrastructure:** Docker, Docker Compose

## Algorithm

Uses dynamic programming (coin-change variant) to correctly handle arbitrary pack sizes.

## Running

```bash
make up
```

- Frontend: http://localhost:3000
- API: http://localhost:8080

## Running locally (without Docker)

Redis must be running locally on port 6379. Start it with:

```bash
docker run -p 6379:6379 redis:7-alpine
```

Then run the backend:

```bash
cd backend && go run ./cmd/server
```

Then run the frontend:

```bash
cd frontend && npm run dev
```

## Running tests

```bash
make test
```

## API

| Method | Endpoint       | Description               |
|--------|----------------|---------------------------|
| GET    | /api/packs     | Get current pack sizes    |
| PUT    | /api/packs     | Update pack sizes         |
| POST   | /api/calculate | Calculate packs for order |

### PUT /api/packs

```json
{ "pack_sizes": [250, 500, 1000, 2000, 5000] }
```

### POST /api/calculate

```json
{ "order": 12001 }
```

Response:

```json
{ "packs": { "5000": 2, "2000": 1, "250": 1 }, "total_items": 12250, "total_packs": 4 }
```

## Project structure

```
pack-calculator/
├── docker-compose.yml
├── backend/
│   ├── cmd/server/main.go
│   └── internal/
│       ├── redis/          # Redis client initialization
│       ├── repository/     # PackRepository interface
│       ├── handler/        # HTTP handlers
│       └── calculator/     # Pack calculation algorithm
└── frontend/
    ├── app/                # Next.js App Router pages
    ├── components/         # React client components
    └── lib/                # API client functions
```