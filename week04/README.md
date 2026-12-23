# Week 4 — HTTP and Go Web Server
## B1. HTTP Request and Response
Request line:
```text
GET /books/2 HTTP/1.1
```
Request headers:
```text
Host: localhost:8080
User-Agent: curl/8.23.0
```
Response status line:
```text
HTTP/1.1 200 OK
```
Response headers:
```text
Content-Type: application/json
Content-Length: 64
```
## B2. HTTP Status Codes
### GET /health
Expected: 200 OK
Output:
```text
HTTP/1.1 200 OK
Content-Type: text/plain; charset=utf-8
Content-Length: 2
ok
```
### POST /health
Expected: 405 Method Not Allowed
Output:
```text
HTTP/1.1 405 Method Not Allowed
Allow: GET, HEAD
Content-Type: text/plain; charset=utf-8
X-Content-Type-Options: nosniff
Content-Length: 19
Method Not Allowed
```
### GET /books/0
Expected: 400 Bad Request
Output:
```text
HTTP/1.1 400 Bad Request
Content-Type: application/json
Content-Length: 42
{"error":"id must be a positive integer"}
```
### GET /books/2
Expected: 200 OK
Output:
```text
HTTP/1.1 200 OK
Content-Type: application/json
Content-Length: 64
{"id":2,"title":"Let's Go","author":"Alex Edwards","year":2022}
```
### GET /nothing
Expected: 404 Not Found
Output:
```text
HTTP/1.1 404 Not Found
Content-Type: text/plain; charset=utf-8
X-Content-Type-Options: nosniff
Content-Length: 19
404 page not found
```
## B3. Book Count Endpoint
The registration order does not matter because ServeMux selects the more specific route. Therefore, GET /books/count takes priority over GET /books/{id}.
## I1. Fix the HTTP Status Code
The original handler writes the response body before setting the status code, so HTTP 200 is sent automatically. The problem is fixed by setting the headers and status code before writing the response body.
## I4. Timeout per Request
When the workers exceed the 50 ms time limit, the context is cancelled and the workers stop processing. For this exercise, the server returns 504 Gateway Timeout to indicate that the worker operation exceeded its deadline.
## Self-study
The HTTP router receives the request and calls the summary handler. The handler passes the request context to the CountChannels function, where workers process books using channels. The results are collected and returned to the client in JSON format. If the client disconnects, the context is cancelled and the workers stop processing.
### Successful request
```text
curl.exe -i "http://localhost:8080/books/summary?after=1990"
HTTP/1.1 200 OK
Content-Type: application/json
Date: Tue, 22 Dec 2026 22:57:14 GMT
Content-Length: 40
{"after":1990,"count":455,"total":1000}
```
### Unknown route
```text
curl.exe -i "http://localhost:8080/authors"
HTTP/1.1 404 Not Found
Content-Type: text/plain; charset=utf-8
X-Content-Type-Options: nosniff
Date: Tue, 22 Dec 2026 22:57:22 GMT
Content-Length: 19
404 page not found
```
## A2. Concurrency check
Concurrent GET /books/summary requests should not cause a data race because they only read shared book data and use independent workers and channels.
The concurrent requests were tested without the race detector because the required compiler was unavailable.