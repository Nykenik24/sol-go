package raw

import (
	"errors"
	"fmt"

	"github.com/tetratelabs/wazero/api"
)

// Handles are pointers into wasm memory.
type (
	Value  uint32
	Array  uint32
	Object uint32
	Entry  uint32
)

// Type matches the W_* codes in shim.c.
type Type int32

const (
	Null Type = iota
	Bool
	Int
	Float
	String
	Char
	ArrayType
	ObjectType
)

// Style selects one of the library's serialization presets.
type Style int32

const (
	Default Style = iota
	Mini
	JSON
)

var ErrOOM = errors.New("sol: out of memory")

// ParseError mirrors sol_error.
type ParseError struct {
	Kind, Message, Span string
	Pos, Len, Line      int
}

func (e *ParseError) Error() string {
	return fmt.Sprintf("sol: line %d: %s: %s", e.Line, e.Kind, e.Message)
}

// Parse returns a document that the caller must Free.
func (m *Module) Parse(src []byte) (v Value, err error) {
	err = m.withCString(src, func(p uint64) { v = Value(m.call("w_parse", p)) })
	if err == nil && v == 0 {
		err = &ParseError{
			Kind:    m.cstr(m.call("w_err_kind")),
			Message: m.cstr(m.call("w_err_message")),
			Span:    m.cstr(m.call("w_err_span")),
			Pos:     int(uint32(m.call("w_err_pos"))),
			Len:     int(uint32(m.call("w_err_len"))),
			Line:    int(uint32(m.call("w_err_line"))),
		}
	}
	return v, err
}

// Free releases a root value and everything it owns.
func (m *Module) Free(v Value) { m.call("w_free", uint64(v)) }

// Call the accessor that matches Type(v).
func (m *Module) Type(v Value) Type     { return Type(int32(m.call("w_type", uint64(v)))) }
func (m *Module) Bool(v Value) bool     { return uint32(m.call("w_bool", uint64(v))) != 0 }
func (m *Module) Int(v Value) int64     { return int64(m.call("w_int", uint64(v))) }
func (m *Module) Float(v Value) float64 { return api.DecodeF64(m.call("w_float", uint64(v))) }
func (m *Module) Char(v Value) byte     { return byte(m.call("w_char", uint64(v))) }
func (m *Module) Array(v Value) Array   { return Array(m.call("w_arr", uint64(v))) }
func (m *Module) Object(v Value) Object { return Object(m.call("w_obj", uint64(v))) }

func (m *Module) Str(v Value) string {
	p := m.call("w_str_data", uint64(v))
	return m.read(uint32(p), uint32(m.call("w_str_len", uint64(v))))
}

func (m *Module) ArrayLen(a Array) int { return int(uint32(m.call("w_array_size", uint64(a)))) }
func (m *Module) ArrayGet(a Array, i int) Value {
	return Value(m.call("w_array_get", uint64(a), uint64(i)))
}

func (m *Module) ObjectLen(o Object) int { return int(uint32(m.call("w_object_size", uint64(o)))) }
func (m *Module) ObjectEntry(o Object, i int) Entry {
	return Entry(m.call("w_object_entry", uint64(o), uint64(i)))
}
func (m *Module) EntryKey(e Entry) string  { return m.cstr(m.call("w_entry_key", uint64(e))) }
func (m *Module) EntryValue(e Entry) Value { return Value(m.call("w_entry_value", uint64(e))) }

// Constructors return 0 on allocation failure.
func (m *Module) NewNull() Value       { return Value(m.call("w_new_null")) }
func (m *Module) NewInt(i int64) Value { return Value(m.call("w_new_int", uint64(i))) }
func (m *Module) NewChar(c byte) Value { return Value(m.call("w_new_char", uint64(c))) }
func (m *Module) NewArray() Value      { return Value(m.call("w_new_array")) }
func (m *Module) NewObject() Value     { return Value(m.call("w_new_object")) }
func (m *Module) NewFloat(f float64) Value {
	return Value(m.call("w_new_float", api.EncodeF64(f)))
}

func (m *Module) NewBool(b bool) Value {
	var i uint64
	if b {
		i = 1
	}
	return Value(m.call("w_new_bool", i))
}

func (m *Module) NewString(s string) (v Value, err error) {
	err = m.withCString([]byte(s), func(p uint64) { v = Value(m.call("w_new_str", p)) })
	if err == nil && v == 0 {
		err = ErrOOM
	}
	return v, err
}

// ArrayAppend consumes child, even on failure.
func (m *Module) ArrayAppend(a Array, child Value) error {
	if uint32(m.call("w_array_append", uint64(a), uint64(child))) == 0 {
		return ErrOOM
	}
	return nil
}

// ObjectSet consumes child, even on failure.
func (m *Module) ObjectSet(o Object, key string, child Value) error {
	var ok bool
	err := m.withCString([]byte(key), func(p uint64) {
		ok = uint32(m.call("w_object_set", uint64(o), p, uint64(child))) != 0
	})
	if err != nil {
		m.Free(child)
		return err
	}
	if !ok {
		return ErrOOM
	}
	return nil
}

func (m *Module) Stringify(v Value, s Style) (string, error) {
	p := m.call("w_stringify", uint64(v), uint64(s))
	if p == 0 {
		return "", errors.New("sol: stringify failed")
	}
	defer m.call("w_dealloc", p)
	return m.cstr(p), nil
}

func (m *Module) StringifyIndent(v Value, indent int) (string, error) {
	p := m.call("w_stringify_indent", uint64(v), uint64(indent))
	if p == 0 {
		return "", errors.New("sol: stringify failed")
	}
	defer m.call("w_dealloc", p)
	return m.cstr(p), nil
}
