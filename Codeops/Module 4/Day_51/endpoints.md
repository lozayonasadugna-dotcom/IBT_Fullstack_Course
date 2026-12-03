# Addis Eats API v1 — Endpoint Design

REST API contract for Addis Eats over the next 24 days. All routes live under `/api/v1` and use plural resource nouns.

| Method | Path | Purpose | Success Status | Failure Status |
| :--- | :--- | :--- | :---: | :---: |
| `GET` | `/api/v1/restaurants` | List restaurants with optional area, cuisine, and pagination query filters | `200` | `400` |
| `GET` | `/api/v1/restaurants/{id}` | Get details for one restaurant | `200` | `404` |
| `GET` | `/api/v1/restaurants/{id}/menu` | List menu items belonging to one restaurant | `200` | `404` |
| `POST` | `/api/v1/restaurants/{id}/menu` | Add a new menu item to a restaurant | `201` | `403` |
| `PATCH` | `/api/v1/restaurants/{id}/menu/{itemId}` | Update part of a menu item, such as price or availability | `200` | `400` |
| `DELETE` | `/api/v1/restaurants/{id}/menu/{itemId}` | Delete a menu item from a restaurant | `204` | `404` |
| `POST` | `/api/v1/orders` | Create a new order | `201` | `400` |
| `GET` | `/api/v1/orders/{id}` | Read a single order by ID | `200` | `404` |
| `PATCH` | `/api/v1/orders/{id}/status` | Update the status of an order | `200` | `409` |
| `DELETE` | `/api/v1/orders/{id}` | Cancel an order | `204` | `409` |
| `POST` | `/api/v1/payments/telebirr` | Start a TeleBirr ETB payment for an order | `201` | `503` |
| `GET` | `/api/v1/payments/{id}` | Check the status of a payment | `200` | `404` |
| `POST` | `/api/v1/auth/login` | Log in with credentials and receive an auth token | `200` | `401` |
| `POST` | `/api/v1/auth/refresh` | Refresh an expired auth token | `200` | `401` |