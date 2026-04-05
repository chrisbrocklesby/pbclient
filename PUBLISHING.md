# Publishing

## 1. Replace placeholders

Update these placeholders before publishing:

- `github.com/yourname/pb`
- `Your Name`
- example credentials in `README.md` and `example/main.go`

## 2. Create the repo

Create a public Git repository at the exact module path you use in `go.mod`.

Example:

- module path: `github.com/chris/pb`
- repository: `https://github.com/chris/pb`

## 3. Push the code

```bash
git init
git add .
git commit -m "Initial commit"
git branch -M main
git remote add origin git@github.com:yourname/pb.git
git push -u origin main
```

## 4. Publish a version

```bash
make release VERSION=v0.1.0
```

## 5. Warm the Go proxy / pkg.go.dev index

```bash
make request-index VERSION=v0.1.0
```

## 6. Verify

- `go list -m github.com/yourname/pb@v0.1.0`
- open `https://pkg.go.dev/github.com/yourname/pb`

## Notes

- For `v2+`, the module path must include the major version suffix, such as `github.com/yourname/pb/v2`.
- The `release` target creates and pushes a Git tag. Publishing to the Go ecosystem is driven by your VCS tags, not by uploading directly to a central package server.
