# URL Shortener
A simple URL shortener in Go.

## Features
-Create short URLs
-Redirect short URLs
-URL validation
-In-memory storage

## Installation
```bash
git clone <repository-url>
cd url-shortener
go mod tidy
```

## Run
```bash
go run main.go
```
Server runs on:

```text

http://localhost:8080

```
## API
### Create Short URL
**POST** `/shorten`
Request:
```json
{
  "long_url": "https://google.com"
}
```
Response:
```json

{

  "short_url": "http://localhost:8080/abc123"

}

```

### Redirect
**GET** `/{short_code}`
Example:
```text
http://localhost:8080/abc123
```
## Tests
```bash
go test ./...
```