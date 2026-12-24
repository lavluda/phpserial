package phpserial_test

import (
	"fmt"

	"github.com/lavluda/phpserial"
)

func Example() {
	text, err := phpserial.Marshal(map[string]any{"id": 7, "tags": []string{"a", "b"}})
	fmt.Println(text, err)

	value, err := phpserial.Unmarshal(`a:2:{i:0;s:3:"Ada";i:1;d:1.5;}`)
	fmt.Println(value, err)
	// Output:
	// a:2:{s:2:"id";i:7;s:4:"tags";a:2:{i:0;s:1:"a";i:1;s:1:"b";}} <nil>
	// [Ada 1.5] <nil>
}
