# Travel Offers API

A small REST API for travel offers, built with **Go** and **MariaDB**.
I built this project to get started with Go and to compare it with my Django REST Framework experience.

## Tech Stack

- **Go** with the standard library (`net/http`, `database/sql`), no framework
- **MariaDB** running in Docker
- **go-sql-driver/mysql** as database driver

## Getting Started

Requirements: Go 1.22+ and Docker.

```bash
docker compose up -d
go run .
```

The API runs on `http://localhost:8080`. The database is created and filled with sample data on first start (`init.sql`).

## Endpoints

| Method | Endpoint       | Description                                           |
| :----- | :------------- | :---------------------------------------------------- |
| `GET`  | `/health`      | Health check                                          |
| `GET`  | `/offers`      | List all offers, sorted by departure date             |
| `GET`  | `/offers/{id}` | Get a single offer (`404` if not found)               |
| `POST` | `/offers`      | Create a new offer (`201`, or `400` on invalid input) |

### Example: create an offer

`POST http://localhost:8080/offers`

```json
{
  "destination": "Rom",
  "hotel": "Hotel Roma",
  "price": 799,
  "departure_date": "2027-07-01",
  "nights": 5
}
```

Validation: `destination` and `hotel` must not be empty, `price` and `nights` must be greater than 0, `departure_date` must use the format `YYYY-MM-DD`.

## How I used AI

I built the first endpoints step by step with an AI assistant explaining Go concepts to me (structs, error handling with `if err != nil`, `defer`, `rows.Scan`).
For the `POST /offers` endpoint I used **Claude Code** as a coding agent and reviewed the result before using it.

- **What worked well:** The generated code worked as expected, including safe SQL placeholders, input validation and correct status codes.
- **What I checked:** I reviewed every command the agent wanted to run before allowing it, and I went through each change one by one to understand what happens.
- **What I learned:** Go is a quite readable language. Many concepts feel similar to Django, mainly the syntax is different, and Go makes me handle every error explicitly.

## What I would improve next

- Store prices as integer cents or a decimal type instead of `float64` to avoid rounding errors
- Return `departure_date` as `YYYY-MM-DD` instead of a full timestamp
- Log internal errors so they can be debugged on a server
- Use consistent JSON error responses in all handlers
- Read database credentials from environment variables instead of hardcoding them
