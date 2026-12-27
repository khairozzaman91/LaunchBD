# LaunchBD Backend

The Go REST API powering **LaunchBD**, a product discovery and community voting platform.

The backend handles product submissions, product discovery, category management, search, anonymous voting, leaderboard data, and product image uploads.

## Technology Stack

- **Go 1.27.1** – Backend development
- **PostgreSQL** – Relational database
- **SQL** – Database queries
- **REST API** – HTTP communication
- **Supabase Storage** – Product image storage

## Requirements

- Go 1.27.1 or compatible version
- PostgreSQL database
- Supabase project with a Storage bucket named `product-images`

## Getting Started

1. Clone the repository.
2. Open the backend directory:

   `cd backend`

3. Install dependencies:

   `go mod download`

4. Configure your environment variables in `.env`.

5. Run database migrations.

6. Start the API:

   `go run ./cmd/api`

The API runs at:

`http://localhost:8080`

## Environment Configuration

Configure the following environment variables in your local `.env` file:

- `DATABASE_URL` – PostgreSQL connection string
- `SUPABASE_URL` – Supabase project URL
- `SUPABASE_SECRET_KEY` – Supabase secret key

Keep your `.env` file private. Never commit secrets or credentials to GitHub.

## API Endpoints

| Method | Endpoint                        | Purpose                                    |
| ------ | ------------------------------- | ------------------------------------------ |
| GET    | `/health`                       | API health check                           |
| GET    | `/api/v1/categories`            | Get product categories                     |
| POST   | `/api/v1/products`              | Submit a product                           |
| GET    | `/api/v1/products`              | Get products with pagination and filtering |
| GET    | `/api/v1/products/{slug}`       | Get product details                        |
| GET    | `/api/v1/products/search`       | Search products                            |
| POST   | `/api/v1/products/{id}/votes`   | Vote for a product                         |
| GET    | `/api/v1/leaderboard`           | Get popular products                       |
| POST   | `/api/v1/uploads/product-image` | Upload a product image                     |

## Architecture

The backend follows a layered architecture:

**Handler → Service → Repository → PostgreSQL**

- **Handler Layer:** Handles HTTP requests and responses.
- **Service Layer:** Contains application business logic.
- **Repository Layer:** Manages database operations.
- **Database Layer:** Connects the application to PostgreSQL.

This separation improves maintainability and keeps application responsibilities organized.

## Database

LaunchBD uses PostgreSQL to store product, category, and voting information.

Database schema changes are managed through SQL migration files.

## Image Uploads

Product images are uploaded through the backend API and stored in Supabase Storage.

Supported formats:

- JPEG
- PNG
- WebP

Maximum image size: **5 MB**

The API returns a public image URL after a successful upload.

## Health Check

Open:

`http://localhost:8080/health`

Expected response:

    {"status":"ok","service":"LaunchBD API"}

## Testing

Run backend tests:

`go test ./...`

Build the backend:

`go build ./...`

## Project Status

**Version:** V1

**Status:** In Development

---

Part of the LaunchBD project.
