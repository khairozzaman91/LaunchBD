# LaunchBD

### Discover. Launch. Get Feedback.

LaunchBD is a product discovery platform where makers and developers can submit their products, explore interesting projects, and support products through community votes.

The goal is to help people discover useful products, give creators a place to showcase their work, and highlight interesting projects through community engagement.

## What is LaunchBD?

LaunchBD brings product discovery and community feedback together in one place.

Users can explore products, browse by category, search for specific products, view product details, and vote for products they find interesting.

Creators can submit their products with descriptions, categories, and images so others can discover them.

## Key Features

- **Product Discovery** – Explore products shared by the community.
- **Product Submission** – Submit a product with its name, description, category, and image.
- **Category Browsing** – Discover products by category.
- **Product Search** – Find products using search.
- **Community Voting** – Vote for products you like.
- **Leaderboard** – Discover popular products based on community votes.
- **Product Details** – View individual product information.
- **Image Uploads** – Upload product images using Supabase Storage.
- **Responsive Interface** – Browse the platform on different screen sizes.

## Technology Stack

### Frontend

- Next.js
- React
- JavaScript
- CSS

### Backend

- Go (Golang)
- REST API
- PostgreSQL
- SQL

### Storage & Services

- Supabase PostgreSQL
- Supabase Storage
- Git & GitHub

## Architecture

LaunchBD uses a separate frontend and backend.

- The **Next.js frontend** provides the user interface and communicates with the backend API.
- The **Go backend** handles application logic and API requests.
- **PostgreSQL** stores application data.
- **Supabase Storage** stores uploaded product images.

The backend follows a layered architecture:

**Handler → Service → Repository → PostgreSQL**

This separation keeps the application organized and makes the backend easier to maintain and extend.

## Project Goals

LaunchBD is being developed as a practical product discovery platform with a focus on clean architecture, maintainable code, and a straightforward user experience.

The project also demonstrates full-stack development using Go, PostgreSQL, and Next.js.

## Project Status

🚧 **Currently in development — V1**

---

Built with Go, Next.js, and PostgreSQL.
