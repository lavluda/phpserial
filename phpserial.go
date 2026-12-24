// Package phpserial reads and writes the text format of PHP's serialize() and
// unserialize() for null, booleans, numbers, strings and arrays.
//
// Objects, enums and references are refused, so text from outside cannot name a
// class. The decoder checks each length against the input before it allocates.
package phpserial

import "errors"

var (
	// ErrSyntax reports text that is not one complete serialized value.
	ErrSyntax = errors.New("phpserial: malformed input")
	// ErrUnsupported reports a value that this package does not read or write,
	// such as a PHP object or a Go struct.
	ErrUnsupported = errors.New("phpserial: unsupported value")
	// ErrDepth reports arrays that are nested deeper than MaxDepth.
	ErrDepth = errors.New("phpserial: nested too deeply")
)

// MaxDepth is the deepest nesting of arrays, the default limit of PHP.
const MaxDepth = 4096
