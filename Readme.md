# RateLimiter API

A simple HTTP rate limiter using Redis sorted sets to limit requests per user.

**Default limit: 5 requests per 60 seconds per key.**

## Requirements

- Go 1.20+
- Redis server running locally (default port 6379)

## Running

```bash
# clone the repo
git clone <repo-url>
cd <repo-directory>

# run the server
go run main.go
```

Server will start at `http://localhost:3000`.

## API

### POST /check

Checks if a user can make a request and returns remaining requests and reset time.

**Request Body:**

```json
{
  "key": "user-unique-id"
}
```

**Response Body:**

```json
{
  "allowed": true,
  "remaining": 3,
  "reset_in": 42
}
```

- `allowed`: `true` if request permitted, `false` if rate limited
- `remaining`: requests left in current window
- `reset_in`: seconds until oldest request expires

Returns HTTP 429 when limit exceeded.

## Example

```bash
curl -X POST http://localhost:3000/check \
  -H "Content-Type: application/json" \
  -d '{"key":"user123"}'
```
