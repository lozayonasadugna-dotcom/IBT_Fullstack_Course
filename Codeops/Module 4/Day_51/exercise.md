# Day 51 Exercises - Backend Fundamentals

## Exercise 1
Think of a server like a dedicated clerk sitting behind a service window at a busy office. The clerk does not walk out looking for people; instead, they stay at their window, watch for visitors, and wait for someone to step up with a request. Every time a person asks a question or hands over a request, the clerk listens, checks the rules, gives back one clear answer, and waits for the next person. Nothing starts until someone steps up to ask first, and if the clerk leaves the window and stops listening, the service is down until someone steps back in to run it.

## Exercise 2
| Method | Full Path | Status Code | Request Body? |
| :--- | :--- | :---: | :---: |
| GET | /api/v1/restaurants?area=Bole&page=1 | 200 | No |
| POST | /api/v1/orders | 201 | Yes |
| DELETE | /api/v1/orders/91 | 204 | No |

## Exercise 3
Chosen request: POST /api/v1/orders

Request headers:
- Host: Tells the server which domain name or host the request is targeting.
- Content-Type: Tells the server that the request body is sent as JSON.
- Accept: Tells the server that the client wants JSON back in the response.
- Authorization: Sends the caller's credentials (such as a Bearer token) to identify who is asking.

Response headers:
- Content-Type: Confirms that the response body is formatted as JSON.
- Location: Gives the path of the newly created resource so the client knows where to find it.
- Date: Shows when the server generated and sent the response.
- Cache-Control: Tells the client or intermediate caches whether and how the response can be cached.

## Exercise 4
```http
POST /api/v1/orders HTTP/1.1
Host: api.addiseats.et
Content-Type: application/json
Accept: application/json
Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.example

{
  "restaurantId": 14,
  "area": "Bole",
  "paymentMethod": "telebirr",
  "items": [
    {
      "menuItemId": 7,
      "qty": 2
    }
  ]
}