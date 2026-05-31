# Application Maturity Assessment

An agent that analyzes web applications and reports **the good, the bad, and the ugly** — with a maturity score, category pipelines (Ugly → Bad → Good), and prioritized recommendations.

**Repository:** https://github.com/durgakar/application-maturity-assessment

## Architecture

| Layer | Stack |
|-------|-------|
| Backend agent | Go 1.24 — HTTP probe, HTML parse, security/performance/a11y/SEO checks |
| Frontend UI | Next.js 15 + React 19 + Tailwind CSS 4 |
| Deployment | Docker Compose (backend :8080, frontend :3000) |

## What it analyzes

- **Security** — HTTPS, HSTS, CSP, X-Frame-Options, etc.
- **Performance** — response time, compression, payload size, cache headers
- **Reliability** — HTTP status, valid HTML, Content-Type
- **Accessibility** — lang, viewport, alt text, semantic HTML
- **SEO & Modern** — title, meta description, Open Graph, CDN hints

Each category gets a score (0–100), a maturity level (`ugly` / `bad` / `good`), and a visual pipeline showing current position and steps to improve.

## Quick start (local)

### Backend

```bash
cd backend
go mod tidy
go run ./cmd/server
```

API: `POST http://localhost:8080/api/analyze` with body `{"url":"https://example.com"}`

### Frontend

```bash
cd frontend
npm install
NEXT_PUBLIC_API_URL=http://localhost:8080 npm run dev
```

Open http://localhost:3000

### Docker

```bash
docker compose up --build
```

## Deploy

Push to GitHub and deploy:

- **Backend** — Railway, Render, Fly.io, or any container host (port 8080)
- **Frontend** — Vercel or container (set `NEXT_PUBLIC_API_URL` to your backend URL)

## API

### `POST /api/analyze`

```json
{ "url": "https://example.com" }
```

Returns overall score, category breakdowns, good/bad/ugly findings, pipeline stages, and recommendations.

### `GET /health`

Health check endpoint.

## License

MIT
