# phpserial

[![CI](https://github.com/lavluda/phpserial/actions/workflows/test.yml/badge.svg?branch=main)](https://github.com/lavluda/phpserial/actions/workflows/test.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/lavluda/phpserial.svg)](https://pkg.go.dev/github.com/lavluda/phpserial)
[![Version](https://img.shields.io/github/v/tag/lavluda/phpserial?label=version&sort=semver)](https://github.com/lavluda/phpserial/tags)
[![Go version](https://img.shields.io/github/go-mod/go-version/lavluda/phpserial)](https://github.com/lavluda/phpserial/blob/main/go.mod)
[![License](https://img.shields.io/github/license/lavluda/phpserial)](https://github.com/lavluda/phpserial/blob/main/LICENSE)
[![Open issues](https://img.shields.io/github/issues/lavluda/phpserial)](https://github.com/lavluda/phpserial/issues)

**PHP `serialize()` and `unserialize()` for Go, without dependencies.**

[Install](#install) · [Quick start](#quick-start) · [Security](#security) · [Limits](#limits) · [License](#license)

Reads and writes the same text as PHP, so a Go and a PHP program can share stored data.

## Install

```sh
go get github.com/lavluda/phpserial
```

Requires Go 1.24 or later.

## Quick start

```go
text, err := phpserial.Marshal(map[string]any{"id": 7, "tags": []string{"a", "b"}})
// a:2:{s:2:"id";i:7;s:4:"tags";a:2:{i:0;s:1:"a";i:1;s:1:"b";}}

value, err := phpserial.Unmarshal(`a:2:{i:0;s:3:"Ada";i:1;d:1.5;}`)
// []any{"Ada", 1.5}

name, err := phpserial.UnmarshalString(`s:3:"Ada";`)
```

| PHP | Go |
| --- | --- |
| null, bool, int, float, string | `nil`, `bool`, `int64`, `float64`, `string` |
| array with the keys 0, 1, 2... in order | `[]any` |
| another array | `map[string]any`, integer keys as decimal text |

`Marshal` also takes named types, pointers, typed slices and maps, and byte slices (as
a string). Floats have the text that PHP writes with its default `serialize_precision`.

## Security

- Objects, enums and references are refused with `ErrUnsupported`.
- A length is checked against the input before memory is allocated.
- Arrays can be nested 4096 deep, the default limit of PHP. `ErrDepth` reports more.
- Malformed input gives `ErrSyntax`, never a panic. A fuzz test checks this.

## Limits

- A Go map has no order. `Marshal` writes integer keys in number order, then the other
  keys in text order.
- Text after the value is an error. PHP 8.3 and later only warn about it.
- Go structs are not written.

## Tests

`testdata/generate.php` wrote the vectors with PHP 8.4.

## Contributing

Bug reports and pull requests are welcome. For a large change, please
[open an issue](https://github.com/lavluda/phpserial/issues) first. Run `go test ./...` before you send a pull request.

## License

[MIT](https://github.com/lavluda/phpserial/blob/main/LICENSE)
