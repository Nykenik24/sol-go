package main

import (
	"fmt"
	"log"

	"github.com/nykenik24/sol-go/sol"
)

func main() {
	codec := sol.NewCodec()
	defer codec.Close()

	doc, err := codec.Parse([]byte(`{
		name: "sol"
		version: 1
		tags: ["go", "wasm"]
	}`))
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("parsed:")
	fmt.Println(doc.StringifyIndented(0))

	if _, err := doc.SetMember("name", "sol-go"); err != nil {
		log.Fatal(err)
	}

	items := sol.NewArray()
	if _, err := items.Push(1); err != nil {
		log.Fatal(err)
	}
	entry, err := items.Push("two")
	if err != nil {
		log.Fatal(err)
	}
	entry.SetToString("three")

	if _, err := doc.SetMember("items", items); err != nil {
		log.Fatal(err)
	}

	out, err := codec.Marshal(doc, sol.JSON)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("json:")
	fmt.Println(string(out))

	// Sol also supports parsing JSON!
	jsonDoc, err := codec.Parse([]byte(`{
		"format": "json",
		"abc": 123,
		"nested": {"json": "cool", items: [1, 2, 3]}
	}`))
	if err != nil {
		log.Fatal(err)
	}

	out, err = codec.Marshal(jsonDoc, sol.Default)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("from json:")
	fmt.Println(string(out))
}
