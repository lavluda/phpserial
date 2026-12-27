package phpserial

import (
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
)

// Unmarshal reads one value, as PHP unserialize() does with
// allowed_classes=false.
//
// The result is nil, bool, int64, float64, string, []any or map[string]any. An
// array whose keys are 0, 1, 2... in this order becomes []any, also when it is
// empty. Another array becomes a map, with integer keys as decimal text. Text
// after the value is an error.
func Unmarshal(input string) (any, error) {
	d := decoder{rest: input}
	value, err := d.value(0)
	if err != nil {
		return nil, fmt.Errorf("%w at offset %d", err, len(input)-len(d.rest))
	}
	if d.rest != "" {
		return nil, fmt.Errorf("%w at offset %d: extra data", ErrSyntax, len(input)-len(d.rest))
	}
	return value, nil
}

// UnmarshalString reads a serialized string and refuses any other type.
func UnmarshalString(input string) (string, error) {
	value, err := Unmarshal(input)
	if err != nil {
		return "", err
	}
	text, ok := value.(string)
	if !ok {
		return "", fmt.Errorf("%w: %T is not a string", ErrUnsupported, value)
	}
	return text, nil
}

type decoder struct{ rest string }

func (d *decoder) value(depth int) (any, error) {
	if d.skip("N;") {
		return nil, nil
	}
	if len(d.rest) < 2 {
		return nil, ErrSyntax
	}
	switch kind := d.rest[0]; kind {
	case 'O', 'C', 'E', 'R', 'r':
		return nil, ErrUnsupported
	case 'b', 'i', 'd', 's', 'a':
		if d.rest[1] != ':' {
			return nil, ErrSyntax
		}
		d.rest = d.rest[2:]
		switch kind {
		case 's':
			return d.text()
		case 'a':
			return d.array(depth + 1)
		}
		text, ok := d.until(';')
		if !ok {
			return nil, ErrSyntax
		}
		return scalar(kind, text)
	}
	return nil, ErrSyntax
}

func scalar(kind byte, text string) (any, error) {
	switch {
	case kind == 'b' && (text == "0" || text == "1"):
		return text == "1", nil
	case kind == 'i':
		if n, err := strconv.ParseInt(text, 10, 64); err == nil {
			return n, nil
		}
	case kind == 'd':
		switch text {
		case "NAN":
			return math.NaN(), nil
		case "INF":
			return math.Inf(1), nil
		case "-INF":
			return math.Inf(-1), nil
		}
		// ParseFloat also reads hexadecimal and "infinity", PHP does not.
		if strings.Trim(text, "0123456789+-.eE") == "" {
			// Out of range is infinity, as in PHP.
			if f, err := strconv.ParseFloat(text, 64); err == nil || errors.Is(err, strconv.ErrRange) {
				return f, nil
			}
		}
	}
	return nil, ErrSyntax
}

func (d *decoder) text() (string, error) {
	n, ok := d.length()
	// The text is followed by `";`.
	if !ok || !d.skip(`"`) || n > len(d.rest)-2 || d.rest[n:n+2] != `";` {
		return "", ErrSyntax
	}
	text := d.rest[:n]
	d.rest = d.rest[n+2:]
	return text, nil
}

func (d *decoder) array(depth int) (any, error) {
	if depth > MaxDepth {
		return nil, ErrDepth
	}
	n, ok := d.length()
	// The shortest item is `i:0;N;`.
	if !ok || !d.skip("{") || n > len(d.rest)/6 {
		return nil, ErrSyntax
	}
	// Nested arrays can all claim the rest of the input, so the slices grow with
	// the items that are really there.
	keys, values := []string{}, []any{}
	list := true
	for i := range n {
		key, err := d.key()
		if err != nil {
			return nil, err
		}
		value, err := d.value(depth)
		if err != nil {
			return nil, err
		}
		keys, values = append(keys, key), append(values, value)
		list = list && key == strconv.Itoa(i)
	}
	if !d.skip("}") {
		return nil, ErrSyntax
	}
	if list {
		return values, nil
	}
	out := make(map[string]any, n)
	for i, key := range keys {
		out[key] = values[i]
	}
	return out, nil
}

func (d *decoder) key() (string, error) {
	if !strings.HasPrefix(d.rest, "i:") && !strings.HasPrefix(d.rest, "s:") {
		return "", ErrSyntax
	}
	key, err := d.value(0)
	if err != nil {
		return "", err
	}
	if n, ok := key.(int64); ok {
		return strconv.FormatInt(n, 10), nil
	}
	return key.(string), nil
}

// length reads the digits and the colon before a string or an array.
func (d *decoder) length() (int, bool) {
	text, ok := d.until(':')
	if !ok {
		return 0, false
	}
	n, err := strconv.ParseUint(text, 10, 31)
	return int(n), err == nil
}

func (d *decoder) until(stop byte) (string, bool) {
	text, rest, ok := strings.Cut(d.rest, string(stop))
	if ok {
		d.rest = rest
	}
	return text, ok
}

func (d *decoder) skip(prefix string) bool {
	rest, ok := strings.CutPrefix(d.rest, prefix)
	d.rest = rest
	return ok
}
