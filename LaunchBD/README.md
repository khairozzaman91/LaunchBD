# LaunchBD Frontend

The frontend of **LaunchBD V1**, a product discovery platform built with Next.js, React, JavaScript, and CSS.

Users can discover products, explore categories, search for products, view product details, submit their own products, and vote for products they like.

## Technology Stack

- **Next.js** – App Router
- **React** – UI components
- **JavaScript** – Application logic
- **CSS** – Styling
- **Go REST API** – Backend integration

## Requirements

- Node.js 20.9 or later
- LaunchBD Go API running at `http://localhost:8080`

## Getting Started

1. Clone the repository:

   `git clone YOUR_REPOSITORY_URL`

2. Open the frontend project folder:

   `cd LaunchBD`

3. Install dependencies:

   `npm install`

4. Create your local environment file by copying `.env.example` to `.env.local`.

5. Start the development server:

   `npm run dev`

6. Open your browser:

   `http://localhost:3000`

## Backend Integration

The frontend communicates with the Go backend through a same-origin Next.js API proxy.

**Proxy path:** `/api/backend/*`

The proxy forwards requests to the Go API using the `BACKEND_API_URL` environment variable.

For local development, the default backend URL is:

`http://localhost:8080`

This approach avoids browser CORS requirements during local development.

## Connected API Endpoints

| Method | Endpoint                      | Purpose                                  |
| ------ | ----------------------------- | ---------------------------------------- |
| GET    | `/api/v1/categories`          | Get product categories                   |
| GET    | `/api/v1/products`            | Get products with pagination and filters |
| GET    | `/api/v1/products/search`     | Search products                          |
| GET    | `/api/v1/products/{slug}`     | Get product details                      |
| POST   | `/api/v1/products`            | Submit a product                         |
| GET    | `/api/v1/leaderboard`         | Get popular products                     |
| POST   | `/api/v1/products/{id}/votes` | Vote for a product                       |

## Product Submission

The frontend submits the following product information to the backend:

- Product name
- Website URL
- Tagline
- Description
- Product image URL
- Category ID
- Creator name
- Optional social profile URL

The product image is uploaded to the backend first. The returned image URL is then included in the product submission.

## Voting System

LaunchBD supports anonymous voting.

A unique voter ID is generated once and stored in the visitor's browser using `localStorage`.

Visitors do not need to create an account to vote. The voter ID is sent to the backend with each vote request.

## Environment Configuration

If your Go API uses a different host or port, update `BACKEND_API_URL` in `.env.local`.

Do not commit `.env.local` or other files containing private environment variables.

## Project Status

**Version:** V1

**Status:** In Development

---

Part of the LaunchBD project.
