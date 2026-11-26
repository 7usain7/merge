# merge

A Go CLI tool that takes two executable file paths, embeds them in order using Go's `embed` package, and compiles them into a single executable binary that runs them in sequence (first, then second).

## Requirements

- Go 1.25 or later

## Build

```sh
go build .
```

## Usage

```sh
./merge <first_file> <second_file> [-o output]
```

Or run directly with `go run`:

```sh
go run . <first_file> <second_file> [-o output]
```

### Flags

- `-o string`: Output compiled binary path (defaults to `merged`, or `merged.exe` on Windows). Can be placed before, between, or after the two file paths.
- `-h`, `--help`: Show usage information.

### Example

```sh
./merge test1 test2 -o merged_binaries
./merged_binaries
```

Output:

```text
Hello World (1)
Hello World (2)
```

## How It Works

1. `main.go` validates both input files and copies them into a temporary build directory as `first.bin` and `second.bin`.
2. It writes `go.mod` and `main.go` from the embedded templates (`templates/go.mod.tmpl` and `templates/main.go.tmpl`).
3. It runs `go build` to compile the generated program—with both files embedded via `//go:embed`—into a single output binary.
4. When the compiled binary is executed, it extracts `first` and `second` to a temporary directory with `0700` permissions, runs `first` followed by `second` (forwarding stdin, stdout, stderr, and arguments), and removes the temporary directory on exit.

## Project Structure

```text
.
├── go.mod
├── main.go
└── templates/
    ├── go.mod.tmpl
    └── main.go.tmpl
```

## License

This project is proprietary. The code is publicly visible for portfolio and viewing purposes only. No unauthorized copying, modification, or distribution is permitted. See [License](LICENSE) for details.
