# gopass

Generate cryptographically secure random passwords.

## Install

```sh
go install ./...
```

Or build a local binary:

```sh
go build -o gopass .
```

## Usage

```sh
gopass                 # 16-char password
gopass -l 24 -n 3      # three 24-char
gopass --no-symbols    # alphanumeric only
```

## License

MIT
