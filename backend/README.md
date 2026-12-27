# LaunchBD Backend

LaunchBD is a product discovery and upvote leaderboard platform.

## Requirements

- Go 1.27.1 or compatible installed Go version

## Run

From the project root:

    go run ./cmd/api

The API starts on `http://localhost:8080`.

## Health check

Open:

    http://localhost:8080/health

Expected response:

    {"status":"ok","service":"LaunchBD API"}

## Current scope

This is the initial backend scaffold. PostgreSQL, product submission, anonymous voting,
and leaderboard features will be added in later development steps.
