# LaunchBD Frontend

LaunchBD V1 frontend built with Next.js App Router, React, JavaScript and CSS.

## Requirements
- Node.js 20.9+
- LaunchBD Go API running at `http://localhost:8080`

## Run locally
1. Extract this ZIP.
2. Open the project folder in a terminal.
3. Run `npm install`
4. Copy `.env.example` to `.env.local` (default backend URL is already configured).
5. Run `npm run dev`
6. Open http://localhost:3000

## Backend integration
The frontend uses a same-origin Next.js API proxy at `/api/backend/*`. This forwards requests to the Go backend configured by `BACKEND_API_URL`, so browser CORS is not required for local development.

Connected V1 endpoints:
- `GET /api/v1/categories`
- `GET /api/v1/products?page=&limit=&category_id=&sort=`
- `GET /api/v1/products/search?q=&category_id=&page=&limit=&sort=`
- `GET /api/v1/products/{slug}`
- `POST /api/v1/products`
- `GET /api/v1/leaderboard?page=&limit=`
- `POST /api/v1/products/{id}/votes`

Product submission payload:
`name, website_url, tagline, description, logo_url, category_id, creator_name, social_link`

Vote payload:
`voter_id`

Anonymous voter ID is generated once and stored in the visitor's browser localStorage. It is not a user account.

If your Go API uses a different host/port, update `BACKEND_API_URL` in `.env.local`.
