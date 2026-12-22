# sol-go

A Go binding for Sol, built on top of the [Sol](https://github.com/spelis/sol) WASM implementation (also made by me in this repo).

## Usage

Create a codec with `sol.NewCodec`, and close it when done.

`Codec.Parse` parses Sol source into a `sol.Value`. Values can be changed
with methods such as `SetMember`, `Push`, and the `SetTo*` setters.

`Codec.Marshal` converts a value back into source. Use `sol.Default` for
nice output, `sol.Mini` for compact output, or `sol.JSON` for JSON.

```go
package main

import (
	"fmt"
	"log"

	"github.com/nykenik24/sol-go/sol"
)

func main() {
	codec := sol.NewCodec()
	defer codec.Close()

	root, err := codec.Parse([]byte(`{
		name: "sol"
		version: 1
		tags: ["go", "wasm"]
	}`))
	if err != nil {
		log.Fatal(err)
	}

	if _, err := root.SetMember("name", "sol-go"); err != nil {
		log.Fatal(err)
	}

	items := sol.NewArray()
	if _, err := items.Push(1); err != nil {
		log.Fatal(err)
	}
	if _, err := items.Push("two"); err != nil {
		log.Fatal(err)
	}
	if _, err := root.SetMember("items", items); err != nil {
		log.Fatal(err)
	}

	out, err := codec.Marshal(root, sol.JSON)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(string(out))
}
```
