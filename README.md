# pb

Tiny PocketBase client for Go.

- `map[string]any` requests
- `map[string]any` responses
- automatic auth refresh / re-login
- file uploads by passing `*os.File` in the payload
- small helpers for `Item()` and `Items()`

## Install

```bash
go get github.com/chrisbrocklesby/pbclient
```

## Example

```go
package main

import (
	"fmt"
	"net/url"
	"os"

	"github.com/yourname/pb"
)

func main() {
	client := pb.New("http://127.0.0.1:8090")

	if err := client.Login("users", "test@example.com", "secret123"); err != nil {
		panic(err)
	}

	created, err := client.Post("/api/collections/tasks/records", map[string]any{
		"title": "Hello",
		"done":  false,
	})
	if err != nil {
		panic(err)
	}

	row := pb.Item(created)
	fmt.Println("CREATED:", row["id"], row["title"])

	f, err := os.Open("./test.png")
	if err != nil {
		panic(err)
	}
	defer f.Close()

	uploaded, err := client.Post("/api/collections/tasks/records", map[string]any{
		"title": "With image",
		"image": f,
	})
	if err != nil {
		panic(err)
	}

	fmt.Println("UPLOADED:", pb.Item(uploaded)["id"])

	q := url.Values{}
	q.Set("sort", "-created")
	q.Set("perPage", "5")

	list, err := client.Get(pb.Query("/api/collections/tasks/records", q))
	if err != nil {
		panic(err)
	}

	for _, row := range pb.Items(list) {
		fmt.Println("LIST:", row["id"], row["title"])
	}
}
```

## API

### Create client

```go
client := pb.New("http://127.0.0.1:8090")
```

### Login

Normal user:

```go
err := client.Login("users", "test@example.com", "secret123")
```

Superuser:

```go
err := client.Login("_superuser", "admin@example.com", "secret123")
```

### CRUD

```go
res, err := client.Get("/api/collections/tasks/records")
res, err := client.Post("/api/collections/tasks/records", map[string]any{"title": "Hello"})
res, err := client.Patch("/api/collections/tasks/records/RECORD_ID", map[string]any{"title": "Updated"})
res, err := client.Put("/api/collections/tasks/records/RECORD_ID", map[string]any{"title": "Replaced"})
res, err := client.Delete("/api/collections/tasks/records/RECORD_ID")
```

### Files

If the payload contains `*os.File`, the request is sent as `multipart/form-data`.

```go
f, err := os.Open("./test.png")
if err != nil {
	panic(err)
}
defer f.Close()

res, err := client.Post("/api/collections/tasks/records", map[string]any{
	"title": "With image",
	"image": f,
})
```

### Helpers

Single record:

```go
row := pb.Item(res)
fmt.Println(row["id"], row["title"])
```

List response:

```go
for _, row := range pb.Items(list) {
	fmt.Println(row["id"], row["title"])
}
```

Query params:

```go
q := url.Values{}
q.Set("filter", `done=true`)
q.Set("sort", "-created")

list, err := client.Get(pb.Query("/api/collections/tasks/records", q))
```

## Notes

- Request payloads are `map[string]any` only.
- Response payloads are `map[string]any` only.
- Struct mapping is intentionally not supported.
- Auto refresh happens when needed, and falls back to re-login if refresh fails.

## Publish

Replace `github.com/yourname/pb` in `go.mod`, `README.md`, and `example/main.go` before publishing.

Then use:

```bash
make setup
make check
make release VERSION=v0.1.0
```

See `PUBLISHING.md` for the full flow.
