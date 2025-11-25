# Kaspi Parser

Microservice for retrieving product offers from kaspi.kz marketplace.

## Run

```
go run .
```

Server runs on port 8080. Set PORT environment variable to change.

## API Endpoints

### GET /api/offers/:id

Get offers by article ID.

Example:
```
GET http://localhost:8080/api/offers/145467562
```

Get all pages:
```
GET http://localhost:8080/api/offers/145467562?all=true
```

### POST /api/offers

Get offers by URL or article ID.

Request body:
```json
{
  "url": "https://kaspi.kz/shop/p/apple-iphone-17-pro-256gb-serebristyi-145467562/",
  "allPages": false
}
```

Or:
```json
{
  "articleId": "145467562",
  "allPages": true
}
```

### GET /health

Health check endpoint.

## Response Format

```json
{
  "articleId": "145467562",
  "offersCount": 72,
  "offers": [
    {
      "merchantName": "GreenTech",
      "price": 729000
    }
  ]
}
```

## Environment Variables

- PORT - Server port (default: 8080)
- KASPI_CITY_ID - City ID for Kaspi API (default: 710000000 for Almaty)

