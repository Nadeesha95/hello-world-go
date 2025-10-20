# hello-world-go

## How to run
run your terminal `go run main.go`

Simple Go web service with a single endpoint `/hello-world?name={name}`.

## Behavior

- If name is missing or empty → 400 Bad Request with:
 ```json
  { "error": "Invalid Input" }

- If the first letter of name is in A–M (case-insensitive) → 200 OK with:
```json
{ "message": "Hello {name}" }

If the first letter is in N–Z (case-insensitive) → 400 Bad Request with:
 ```json
  { "error": "Invalid Input" }


