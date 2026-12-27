package phpserial_test

import (
	"encoding/hex"
	"encoding/json"
	"errors"
	"math"
	"os"
	"reflect"
	"runtime"
	"strings"
	"testing"

	"github.com/lavluda/phpserial"
)

// testdata/php_vectors.json was written by PHP 8.4 with testdata/generate.php.
func TestPHPVectors(t *testing.T) {
	data, err := os.ReadFile("testdata/php_vectors.json")
	if err != nil {
		t.Fatal(err)
	}
	var vectors []struct{ Serialized, JSON string }
	if err := json.Unmarshal(data, &vectors); err != nil {
		t.Fatal(err)
	}
	if len(vectors) == 0 {
		t.Fatal("no vectors")
	}
	for _, v := range vectors {
		raw, err := hex.DecodeString(v.Serialized)
		if err != nil {
			t.Fatal(err)
		}
		php := string(raw)
		got, err := phpserial.Unmarshal(php)
		if err != nil {
			t.Errorf("Unmarshal(%s): %v", php, err)
			continue
		}
		// The JSON of PHP has no order for a list with other keys: compare values.
		gotJSON, err := json.Marshal(got)
		if err != nil {
			t.Fatal(err)
		}
		var a, b any
		if json.Unmarshal(gotJSON, &a) != nil || json.Unmarshal([]byte(v.JSON), &b) != nil || !reflect.DeepEqual(a, b) {
			t.Errorf("Unmarshal(%s) = %s, want %s", php, gotJSON, v.JSON)
		}
		if strings.HasPrefix(php, `a:2:{i:1;`) || strings.Contains(php, `"07"`) {
			continue // PHP keeps the order of insertion, a Go map cannot.
		}
		if again, err := phpserial.Marshal(got); err != nil || again != php {
			t.Errorf("Marshal(%#v) = %s, %v, want %s", got, again, err, php)
		}
	}
}

func TestUnmarshalShapes(t *testing.T) {
	for input, want := range map[string]any{
		`i:-3;`:                        int64(-3),
		`a:0:{}`:                       []any{},
		`a:2:{i:0;s:1:"a";i:1;i:2;}`:   []any{"a", int64(2)},
		`a:1:{i:3;s:1:"x";}`:           map[string]any{"3": "x"},
		`a:2:{i:1;s:1:"b";i:0;N;}`:     map[string]any{"1": "b", "0": nil},
		`a:2:{s:1:"k";i:1;s:1:"k";N;}`: map[string]any{"k": nil},
		`d:INF;`:                       math.Inf(1),
		`d:-INF;`:                      math.Inf(-1),
		`d:1.0E+999;`:                  math.Inf(1),
	} {
		got, err := phpserial.Unmarshal(input)
		if err != nil || !reflect.DeepEqual(got, want) {
			t.Errorf("Unmarshal(%s) = %#v, %v, want %#v", input, got, err, want)
		}
	}
	if got, err := phpserial.Unmarshal(`d:NAN;`); err != nil || !math.IsNaN(got.(float64)) {
		t.Errorf("NAN = %v, %v", got, err)
	}
}

func TestUnmarshalRefuses(t *testing.T) {
	nested := func(n int) string {
		return strings.Repeat("a:1:{i:0;", n) + "N;" + strings.Repeat("}", n)
	}
	deepest, err := phpserial.Unmarshal(nested(phpserial.MaxDepth))
	if err != nil {
		t.Errorf("deepest allowed: %v", err)
	}
	if text, err := phpserial.Marshal(deepest); err != nil || text != nested(phpserial.MaxDepth) {
		t.Errorf("writing the deepest allowed: %v", err)
	}
	for want, inputs := range map[error][]string{
		phpserial.ErrSyntax: {
			"", "N", "plain", `b:2;`, `b:;`, `i:`, `i:x;`, `i:1`, `i:9223372036854775808;`, `i;1;`,
			`d:0x1p-2;`, `d:inf;`, `d:infinity;`, `d:;`, `s:5:"ab";`, `s:1:"ab";`, `s:-1:"";`, `s:2:"ab"`, `s:2:"ab`,
			`s:99999999999999999999:"a";`, `a:9:{`, `a:-1:{}`, `a:1:{i:0;`, `a:999999999:{}`, `a:2:{i:0;i:1;}`,
			`a:1:{b:1;i:1;}`, `a:1:{a:0:{}i:1;}`, `a:1:{N;i:1;}`, `i:1;i:2;`, `N;x`,
		},
		phpserial.ErrUnsupported: {
			`O:8:"stdClass":1:{s:1:"a";i:1;}`, `C:3:"Foo":0:{}`, `E:7:"Foo:Bar";`, `a:2:{i:0;i:1;i:1;R:2;}`, `r:1;`,
		},
		phpserial.ErrDepth: {nested(phpserial.MaxDepth + 1)},
	} {
		for _, input := range inputs {
			if got, err := phpserial.Unmarshal(input); !errors.Is(err, want) {
				t.Errorf("Unmarshal(%.40q) = %#v, %v, want %v", input, got, err, want)
			}
		}
	}
}

// Each nested array claims as many items as the rest of the input could hold.
func TestUnmarshalHostileLengths(t *testing.T) {
	input := strings.Repeat("a:10000:{i:0;", 1000) + strings.Repeat("x", 60000)
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	if _, err := phpserial.Unmarshal(input); !errors.Is(err, phpserial.ErrSyntax) {
		t.Error(err)
	}
	runtime.ReadMemStats(&after)
	if got := after.TotalAlloc - before.TotalAlloc; got > 10<<20 {
		t.Errorf("%d bytes of input allocated %d bytes", len(input), got)
	}
}

func TestStrings(t *testing.T) {
	if got, err := phpserial.UnmarshalString(phpserial.MarshalString("héllo")); err != nil || got != "héllo" {
		t.Errorf("round trip: %q, %v", got, err)
	}
	if _, err := phpserial.UnmarshalString(`i:1;`); !errors.Is(err, phpserial.ErrUnsupported) {
		t.Errorf("integer: %v", err)
	}
	if _, err := phpserial.UnmarshalString("abc"); !errors.Is(err, phpserial.ErrSyntax) {
		t.Errorf("plain text: %v", err)
	}
}

func TestMarshalGoValues(t *testing.T) {
	type id uint32
	number := uint32(5)
	for want, value := range map[string]any{
		`i:5;`:                                 &number,
		`N;`:                                   (*uint32)(nil),
		`i:7;`:                                 id(7),
		`d:0.1;`:                               float32(0.1),
		`s:2:"hi";`:                            []byte("hi"),
		`a:0:{}`:                               map[string]any(nil),
		`a:2:{i:0;s:1:"a";i:1;s:1:"b";}`:       []string{"a", "b"},
		`a:2:{i:0;i:1;i:1;i:2;}`:               [2]int{1, 2},
		`a:1:{s:1:"a";i:5;}`:                   map[string]any{"a": &number},
		`a:3:{i:9;b:1;i:10;b:1;s:2:"09";b:1;}`: map[string]bool{"10": true, "09": true, "9": true},
		`a:2:{i:-1;s:1:"x";i:2;s:1:"y";}`:      map[id8]string{2: "y", -1: "x"},
	} {
		if got, err := phpserial.Marshal(value); err != nil || got != want {
			t.Errorf("Marshal(%#v) = %s, %v, want %s", value, got, err, want)
		}
	}
}

type id8 int8

func TestMarshalRefuses(t *testing.T) {
	cycle := map[string]any{}
	cycle["self"] = cycle
	var pointer any
	pointer = &pointer
	for name, c := range map[string]struct {
		value any
		want  error
	}{
		"struct":    {struct{ A int }{1}, phpserial.ErrUnsupported},
		"function":  {[]any{func() {}}, phpserial.ErrUnsupported},
		"float key": {map[float64]int{1.5: 1}, phpserial.ErrUnsupported},
		"too large": {uint64(math.MaxUint64), phpserial.ErrUnsupported},
		"map cycle": {cycle, phpserial.ErrDepth},
		"pointer":   {pointer, phpserial.ErrDepth},
	} {
		if got, err := phpserial.Marshal(c.value); !errors.Is(err, c.want) || got != "" {
			t.Errorf("%s: %.40q, %v", name, got, err)
		}
	}
}

// What the decoder accepts can be written and read again without a change.
func FuzzUnmarshal(f *testing.F) {
	for _, seed := range []string{
		`N;`, `b:1;`, `i:-3;`, `d:1.0E+25;`, `d:NAN;`, `s:2:"ab";`, `a:1:{i:3;a:1:{s:1:"k";N;}}`,
		`a:999999999:{}`, `O:8:"stdClass":0:{}`,
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, input string) {
		value, err := phpserial.Unmarshal(input)
		if err != nil {
			return
		}
		first, err := phpserial.Marshal(value)
		if err != nil {
			t.Fatalf("Marshal(%#v): %v", value, err)
		}
		again, err := phpserial.Unmarshal(first)
		if err != nil {
			t.Fatalf("Unmarshal(%q): %v", first, err)
		}
		if second, err := phpserial.Marshal(again); err != nil || second != first {
			t.Fatalf("%q became %q, %v", first, second, err)
		}
	})
}
