package phpserial

import (
	"cmp"
	"fmt"
	"math"
	"reflect"
	"slices"
	"strconv"
	"strings"
)

// Marshal writes a value as PHP serialize() does.
//
// It takes nil, booleans, integers, floats, strings, byte slices (as a string),
// slices, arrays and maps with string or integer keys, also named types and
// pointers to them. A nil pointer is null, a nil slice or map is an empty array.
//
// A Go map has no order: integer keys come first in number order, then the other
// keys in text order. As in PHP, a key such as "7" is written as an integer.
func Marshal(value any) (string, error) {
	var b strings.Builder
	if err := encode(&b, reflect.ValueOf(value), 0); err != nil {
		return "", err
	}
	return b.String(), nil
}

// MarshalString writes one string as PHP serialize() does.
func MarshalString(text string) string {
	return "s:" + strconv.Itoa(len(text)) + `:"` + text + `";`
}

func encode(b *strings.Builder, v reflect.Value, depth int) error {
	// Pointers count too, so that a value that contains itself ends.
	if depth > MaxDepth {
		return ErrDepth
	}
	switch v.Kind() {
	case reflect.Invalid:
		b.WriteString("N;")
	case reflect.Interface:
		return encode(b, v.Elem(), depth)
	case reflect.Pointer:
		return encode(b, v.Elem(), depth+1)
	case reflect.Bool:
		if v.Bool() {
			b.WriteString("b:1;")
		} else {
			b.WriteString("b:0;")
		}
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		encodeInt(b, v.Int())
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		if v.Uint() > math.MaxInt64 {
			return fmt.Errorf("%w: %d is larger than a PHP integer", ErrUnsupported, v.Uint())
		}
		encodeInt(b, int64(v.Uint()))
	case reflect.Float32, reflect.Float64:
		b.WriteString("d:" + formatFloat(v.Float(), v.Type().Bits()) + ";")
	case reflect.String:
		b.WriteString(MarshalString(v.String()))
	case reflect.Slice, reflect.Array:
		if v.Kind() == reflect.Slice && v.Type().Elem().Kind() == reflect.Uint8 {
			b.WriteString(MarshalString(string(v.Bytes())))
			return nil
		}
		fmt.Fprintf(b, "a:%d:{", v.Len())
		for i := range v.Len() {
			encodeInt(b, int64(i))
			if err := encode(b, v.Index(i), depth+1); err != nil {
				return err
			}
		}
		b.WriteString("}")
	case reflect.Map:
		return encodeMap(b, v, depth)
	default:
		return fmt.Errorf("%w: %s", ErrUnsupported, v.Type())
	}
	return nil
}

func encodeInt(b *strings.Builder, n int64) {
	b.WriteString("i:" + strconv.FormatInt(n, 10) + ";")
}

type mapKey struct {
	text  string
	n     int64
	isInt bool
	value reflect.Value
}

func encodeMap(b *strings.Builder, v reflect.Value, depth int) error {
	keys := make([]mapKey, 0, v.Len())
	for iter := v.MapRange(); iter.Next(); {
		key := mapKey{value: iter.Value()}
		switch k := iter.Key(); {
		case k.Kind() == reflect.String:
			key.text = k.String()
		case k.CanInt():
			key.text = strconv.FormatInt(k.Int(), 10)
		case k.CanUint():
			key.text = strconv.FormatUint(k.Uint(), 10)
		default:
			return fmt.Errorf("%w: map key %s", ErrUnsupported, k.Type())
		}
		n, err := strconv.ParseInt(key.text, 10, 64)
		key.n, key.isInt = n, err == nil && strconv.FormatInt(n, 10) == key.text
		keys = append(keys, key)
	}
	slices.SortFunc(keys, func(a, b mapKey) int {
		switch {
		case a.isInt && b.isInt:
			return cmp.Compare(a.n, b.n)
		case a.isInt:
			return -1
		case b.isInt:
			return 1
		}
		return strings.Compare(a.text, b.text)
	})
	fmt.Fprintf(b, "a:%d:{", len(keys))
	for _, key := range keys {
		if key.isInt {
			encodeInt(b, key.n)
		} else {
			b.WriteString(MarshalString(key.text))
		}
		if err := encode(b, key.value, depth+1); err != nil {
			return err
		}
	}
	b.WriteString("}")
	return nil
}

// formatFloat writes the shortest exact text, as PHP does with its default
// serialize_precision of -1.
func formatFloat(f float64, bits int) string {
	switch {
	case math.IsNaN(f):
		return "NAN"
	case math.IsInf(f, 1):
		return "INF"
	case math.IsInf(f, -1):
		return "-INF"
	}
	mantissa, exponent, _ := strings.Cut(strconv.FormatFloat(f, 'e', -1, bits), "e")
	n, _ := strconv.Atoi(exponent)
	if n >= -4 && n < 17 {
		return strconv.FormatFloat(f, 'f', -1, bits)
	}
	if !strings.Contains(mantissa, ".") {
		mantissa += ".0"
	}
	return fmt.Sprintf("%sE%+d", mantissa, n)
}
