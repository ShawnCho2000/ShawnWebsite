# Shawn's Website

Minimalist photo portfolio and dev hub.

Built with Go, HTMX, and Tailwind.

## Running it
```bash
go run cmd/hub/main.go
```

## Tools
Inject metadata into pictures:
```bash
go run cmd/hub/main.go --inject --file assets/pic.jpg --model "Leica Q2" --iso 100
```
