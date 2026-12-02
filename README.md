# Calculator Project

A small Go exercise for the course BSCCS304 Software Engineering (วิศวกรรมซอฟต์แวร์).

## Features

- `calculator` package: `Add`, `Multiply`, `Divide` (returns 0 on division by zero) and `Sum_n_to_zero` (recursive sum of n down to 0)
- `utils` package: `Add`, `Hello` and a unit test
- `web` package: a simple HTTP handler that echoes the requested path
- GitHub Actions workflow that builds and tests the code on pushes and pull requests to `main`

## Tech stack

- Go 1.22 (module name `hello`)
- GitHub Actions

## Project structure

```
.
├── calculator/   # add, multiply, divide, sum n to zero
├── utils/        # math helpers and tests
├── web/          # HTTP hello handler
├── main.go
└── .github/workflows/go.yml
```

## Usage

```bash
git clone https://github.com/JeerasakAnanta/calculator_v1.0.git
cd calculator_v1.0
go build ./...
go test ./...
```

Note: `main()` in `main.go` is currently empty, so `go run .` produces no output. The demo function `calculator_func` is defined but not called yet.

## Known issues

- `utils.Add` currently multiplies its arguments, so `TestAdd` in `utils/math_test.go` fails.
- The CI workflow uses Go 1.20 while `go.mod` declares Go 1.22.
