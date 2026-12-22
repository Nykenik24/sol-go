package sol

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"

	"github.com/nykenik24/sol-go/internal/raw"
)

func buildSample() Value {
	inner := NewArray()
	inner.PushV(NewInt(2))
	inner.PushV(NewInt(3))

	emptyArr := NewArray()
	emptyObj := NewObject()

	arr := NewArray()
	arr.PushV(NewInt(1))
	arr.PushV(inner)
	arr.PushV(emptyArr)

	objInArr := NewObject()
	objInArr.SetMember("a", NewInt(1))
	arr.PushV(objInArr)

	obj := NewObject()
	obj.SetMember("nullv", NewNull())
	obj.SetMember("boolv", NewBool(true))
	obj.SetMember("intv", NewInt(-42))
	obj.SetMember("floatv", NewFloat(1.5))
	obj.SetMember("strv", NewString("hi"))
	obj.SetMember("charv", NewByte('x'))
	obj.SetMember("arr", arr)
	obj.SetMember("obj", emptyObj)
	return obj
}

func TestCodecParseAndMarshalRoundTrip(t *testing.T) {
	c := NewCodec()
	defer c.Close()

	src := []byte(`{
		nullv: null
		boolv: true
		intv: -42
		floatv: 1.5
		strv: "hi"
		charv: 'x
		arr: [1, [2, 3], [], {a: 1}]
		obj: {}
	}`)

	doc, err := c.Parse(src)
	if err != nil {
		t.Fatal(err)
	}
	want := buildSample()
	if !doc.Compare(want) {
		t.Fatalf("parsed value mismatch: %s", doc.Stringify())
	}

	for _, style := range []Style{Default, Mini, JSON} {
		out, err := c.Marshal(doc, style)
		if err != nil {
			t.Fatalf("style %d: %v", style, err)
		}
		if len(out) == 0 {
			t.Fatalf("style %d: empty output", style)
		}
		back, err := c.Parse(out)
		if err != nil {
			t.Fatalf("style %d: %v: %s", style, err, out)
		}
		if !back.Compare(want) {
			t.Fatalf("style %d round trip mismatch: %s", style, out)
		}
	}
}

func TestCodecPrimitiveRoundTrip(t *testing.T) {
	c := NewCodec()
	defer c.Close()

	cases := []struct {
		src  string
		want Value
	}{
		{`null`, NewNull()},
		{`true`, NewBool(true)},
		{`false`, NewBool(false)},
		{`-9223372036854775807`, NewInt(-9223372036854775807)},
		{`1.25`, NewFloat(1.25)},
		{`"a string"`, NewString("a string")},
		{`'z`, NewByte('z')},
		{`[]`, NewArray()},
		{`{}`, NewObject()},
		{`[[[]]]`, FromVSlice([]Value{
			FromVSlice([]Value{FromVSlice(nil)}),
		})},
	}

	for _, tc := range cases {
		doc, err := c.Parse([]byte(tc.src))
		if err != nil {
			t.Fatalf("%s: %v", tc.src, err)
		}
		if !doc.Compare(tc.want) {
			t.Fatalf("%s: got %s", tc.src, doc.Stringify())
		}
		out, err := c.Marshal(doc, JSON)
		if err != nil {
			t.Fatalf("%s: %v", tc.src, err)
		}
		back, err := c.Parse(out)
		if err != nil {
			t.Fatalf("%s: %v", tc.src, err)
		}
		if !back.Compare(tc.want) {
			t.Fatalf("%s: round trip got %s", tc.src, back.Stringify())
		}
	}
}

func TestCodecParseErrorDiagnostics(t *testing.T) {
	c := NewCodec()
	defer c.Close()

	_, err := c.Parse([]byte("[1, 2"))
	if err == nil {
		t.Fatal("expected error")
	}
	var pe *raw.ParseError
	if !errors.As(err, &pe) {
		t.Fatalf("unexpected error type %T", err)
	}
	if pe.Kind != "UNEXPECTED" || pe.Message == "" || pe.Line != 1 {
		t.Fatalf("incomplete diagnostics: %+v", pe)
	}
	if pe.Span == "" || pe.Len == 0 {
		t.Fatalf("missing span: %+v", pe)
	}

	doc, err := c.Parse([]byte(`[1, 2]`))
	if err != nil {
		t.Fatalf("module unusable after parse error: %v", err)
	}
	if doc.Len() != 2 {
		t.Fatalf("got len %d", doc.Len())
	}
}

func TestCodecErrorCleanupAndReuse(t *testing.T) {
	c := NewCodec()
	defer c.Close()

	root := NewArray()
	root.PushV(NewInt(1))
	root.PushV(NewString("has\x00nul"))
	if _, err := c.Marshal(root, Default); err == nil {
		t.Fatal("expected marshal error")
	}

	if _, err := c.Parse([]byte("bad\x00input")); err == nil {
		t.Fatal("expected parse error")
	}

	for i := 0; i < 20; i++ {
		doc, err := c.Parse([]byte(`{"a": [1, 2, 3]}`))
		if err != nil {
			t.Fatal(err)
		}
		out, err := c.Marshal(doc, JSON)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := c.Parse(out); err != nil {
			t.Fatal(err)
		}
	}
}

func TestCodecLifecycleAndConcurrency(t *testing.T) {
	c := NewCodec()

	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 10; j++ {
				doc, err := c.Parse([]byte(`{"k": [1, 2]}`))
				if err != nil {
					t.Error(err)
					return
				}
				if _, err := c.Marshal(doc, Mini); err != nil {
					t.Error(err)
					return
				}
			}
		}()
	}
	wg.Wait()

	c.Close()
	c.Close()

	if _, err := c.Parse([]byte(`[1]`)); err == nil {
		t.Fatal("expected error after close")
	}
	if _, err := c.Marshal(NewInt(1), Mini); err == nil {
		t.Fatal("expected error after close")
	}
}

func TestValueStringifyDelegatesToSol(t *testing.T) {
	if got := NewNull().Stringify(); got != "null" {
		t.Fatalf("got %q", got)
	}
	if got := NewInt(7).Stringify(); got != "7" {
		t.Fatalf("got %q", got)
	}
	if got := NewString("hi").Stringify(); got != `"hi"` {
		t.Fatalf("got %q", got)
	}
	arr := FromSlice([]int{1, 2})
	if got := arr.Stringify(); got != "[1 2]" {
		t.Fatalf("got %q", got)
	}
	if got := NewInt(7).StringifyIndented(2); got != "7" {
		t.Fatalf("got %q", got)
	}
	obj := NewObject()
	obj.SetMember("a", NewInt(1))
	pretty := obj.StringifyIndented(0)
	if !strings.Contains(pretty, "a = 1") {
		t.Fatalf("got %q", pretty)
	}
	c := NewCodec()
	defer c.Close()
	doc, err := c.Parse([]byte(pretty))
	if err != nil {
		t.Fatal(err)
	}
	if !doc.Compare(obj) {
		t.Fatalf("round trip mismatch: %s", doc.Stringify())
	}
}

func TestValueOperations(t *testing.T) {
	arr := NewArray()
	if !arr.Is(Array) || arr.Len() != 0 {
		t.Fatalf("bad new array: type=%d len=%d", arr.Type(), arr.Len())
	}
	if _, err := arr.PushV(NewInt(1)); err != nil {
		t.Fatal(err)
	}
	if _, err := arr.PushV(NewInt(2)); err != nil {
		t.Fatal(err)
	}
	if arr.Get(1).Int() != 2 {
		t.Fatal("array append/get failed")
	}
	if !arr.Get(-1).Is(Error) || !arr.Get(2).Is(Error) {
		t.Fatal("expected bounds errors")
	}
	notArr := NewInt(1)
	if _, err := notArr.PushV(NewInt(2)); !errors.Is(err, ErrNotArray) {
		t.Fatalf("got %v", err)
	}

	obj := NewObject()
	if _, err := obj.SetMember("a", NewInt(1)); err != nil {
		t.Fatal(err)
	}
	if _, err := obj.SetMember("b", NewInt(2)); err != nil {
		t.Fatal(err)
	}
	if _, err := obj.SetMember("c", NewInt(3)); err != nil {
		t.Fatal(err)
	}
	if err := obj.RemoveMember("b"); err != nil {
		t.Fatal(err)
	}
	keys := obj.Keys()
	if len(keys) != 2 || keys[0] != "a" || keys[1] != "c" {
		t.Fatalf("keys = %v", keys)
	}
	if !obj.GetMember("b").Is(Error) || obj.Has("b") {
		t.Fatal("key was not removed")
	}
	if err := obj.RemoveMember("b"); !errors.Is(err, ErrKeyNotFound) {
		t.Fatalf("got %v", err)
	}
	notObj := NewInt(1)
	if _, err := notObj.SetMember("x", NewNull()); !errors.Is(err, ErrNotObject) {
		t.Fatalf("got %v", err)
	}

	m1 := NewObject()
	m1.SetMember("x", NewInt(1))
	m1.SetMember("y", NewString("two"))
	m2 := NewObject()
	m2.SetMember("y", NewString("two"))
	m2.SetMember("x", NewInt(1))
	if !m1.Compare(m2) {
		t.Fatal("nested object compare failed")
	}
	m2.SetMember("y", NewString("changed"))
	if m1.Compare(m2) {
		t.Fatal("object compare ignored changed field")
	}

	if got := FromMap(map[string]int{"n": 4}); got.GetMember("n").Int() != 4 {
		t.Fatal("FromMap failed")
	}
	if v := AnyToValue(struct{}{}); !v.Is(Error) || v.Error() == nil {
		t.Fatal("AnyToValue should produce an error value")
	}
}

func TestParseInts(t *testing.T) {
	ctx := context.Background()
	m, err := raw.New(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer m.Close(ctx)

	out, err := ParseInts(ctx, m, []byte(`[1, 2, 3]`))
	if err != nil {
		t.Fatal(err)
	}
	if len(out) != 3 || out[0] != 1 || out[2] != 3 {
		t.Fatalf("got %v", out)
	}
	if _, err := ParseInts(ctx, m, []byte(`[1, "x"]`)); err == nil {
		t.Fatal("expected error")
	}
}
