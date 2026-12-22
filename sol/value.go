package sol

import (
	"fmt"
)

/*
Represents a Sol value, ranging from null
to objects.

See [Type] for possible types.
*/
type Value struct {
	kind Type

	boolean bool
	integer int64
	float   float64
	byte    byte
	string  string
	error   error

	array  []Value
	object []Field
}

func newError(err error) Value {
	return Value{
		kind:  Error,
		error: err,
	}
}

// Create a new Null [Value].
func NewNull() Value {
	return Value{
		kind: Null,
	}
}

// Create a new boolean [Value].
func NewBool(b bool) Value {
	return Value{
		kind:    Bool,
		boolean: b,
	}
}

// Create a new integer (64-bit) [Value].
func NewInt(i int64) Value {
	return Value{
		kind:    Int,
		integer: i,
	}
}

// Create a new float (64-bit) [Value].
func NewFloat(f float64) Value {
	return Value{
		kind:  Float,
		float: f,
	}
}

// Create a new byte [Value].
func NewByte(c byte) Value {
	return Value{
		kind: Byte,
		byte: c,
	}
}

// Create a new string [Value].
func NewString(s string) Value {
	return Value{
		kind:   String,
		string: s,
	}
}

// Create an empty array [Value].
func NewArray() Value {
	return Value{
		kind: Array,
	}
}

/*
Create an array [Value] from a slice
of [Value]s.
*/
func FromVSlice(s []Value) Value {
	arr := NewArray()
	arr.array = s
	return arr
}

/*
Create an array [Value] from a slice
of `T`.
*/
func FromSlice[T any](s []T) Value {
	arr := NewArray()
	for _, v := range s {
		sv := AnyToValue(v)
		arr.PushV(sv)
	}
	return arr
}

// Create a new empty object [Value].
func NewObject() Value {
	return Value{
		kind: Object,
	}
}

/*
Create an object [Value] from a map
of [Value]s.
*/
func FromVMap(m map[string]Value) Value {
	obj := NewObject()
	for k, v := range m {
		obj.SetV(k, v)
	}
	return obj
}

/*
Create an object [Value] from a map
of `T`.
*/
func FromMap[T any](m map[string]T) Value {
	obj := NewObject()
	for k, v := range m {
		obj.SetV(k, AnyToValue(v))
	}
	return obj
}

/*
Turn any value into a Sol [Value].

Note: not really ANY value, as only these qualify:
  - [Value]   -> (left intact)
  - nil     -> Null
  - bool    -> Bool
  - int     -> Int
  - float64 -> Float
  - string  -> String
  - byte    -> Byte

Meaning that you should:
  - Use FromSlice to convert any slice that doesn't have slices/maps inside into a Sol array [Value].
  - Use FromMap to convert any map that doesn't have slices/maps inside into a Sol objects [Value].
*/
func AnyToValue(v any) Value {
	switch v := v.(type) {
	case Value:
		return v
	case nil:
		return NewNull()
	case bool:
		return NewBool(v)
	case int:
		return NewInt(int64(v))
	case float64:
		return NewFloat(v)
	case string:
		return NewString(v)
	case byte:
		return NewByte(v)
	}
	return newError(fmt.Errorf("can't convert into Sol value: %v", v))
}

/*
Get the type of a [Value].

Do not use this to check which type
a [Value] has, instead use [Value.Is]
*/
func (v Value) Type() Type {
	return v.kind
}

/*
Check if a [Value] is of a certain Type.

Usage of this function everywhere you
are unsure of which type a [Value] is is
encouraged, as most functions (such as
[Value.Int]) will return fallbacks, others
will return error [Value]s (such as [Value.Get])
and others will directly return "not a ..." errors
(such as [Value.RemoveMember]).
*/
func (v Value) Is(t Type) bool {
	return v.kind == t
}

/*
Check if a [Value] is an error.
*/
func (v Value) IsError() bool {
	return v.Is(Error)
}

/*
Compare two [Value]s.

Two [Value]s of different kinds will never
be equal.

Compares each element of an array or field
of an object recursively if both values are
arrays/objects and have the same length.
*/
func (v Value) Compare(other Value) bool {
	if v.kind != other.kind {
		return false
	}

	switch v.kind {
	case Error:
		return v.error == other.error
	case Null:
		return true
	case Bool:
		return v.boolean == other.boolean
	case Int:
		return v.integer == other.integer
	case Float:
		return v.float == other.float
	case String:
		return v.string == other.string
	case Byte:
		return v.byte == other.byte
	case Array:
		if v.Len() != other.Len() {
			return false
		}
		for i, av := range v.array {
			if !av.Compare(other.Get(i)) {
				return false
			}
		}
		return true
	case Object:
		if v.Len() != other.Len() {
			return false
		}
		for _, f := range v.object {
			if !other.Has(f.Key) {
				return false
			}
			if !f.Value.Compare(other.GetMember(f.Key)) {
				return false
			}
		}
		return true
	}

	return false
}

const (
	boolFallback   bool    = false
	intFallback    int64   = 0
	floatFallback  float64 = 0
	charFallback   byte    = 0
	stringFallback string  = ""
)

/*
Get the [Value] as a boolean. Returns
`false` if the [Value] is not a Bool.

Use [Value.Is]([Bool]) to avoid using the
fallback as an actual value.
*/
func (v Value) Bool() bool {
	if !v.Is(Bool) {
		return boolFallback
	}
	return v.boolean
}

/*
Get the [Value] as an integer (64-bit).
Returns `0` if the [Value] is not an Int.

Use [Value.Is]([Int]) to avoid using the
fallback as an actual value.
*/
func (v Value) Int() int64 {
	if !v.Is(Int) {
		return intFallback
	}
	return v.integer
}

/*
Get the [Value] as an float (64-bit).
Returns `0` if the [Value] is not a Float.

Use [Value.Is]([Float]) to avoid using the
fallback as an actual value.
*/
func (v Value) Float() float64 {
	if !v.Is(Float) {
		return floatFallback
	}
	return v.float
}

/*
Get the [Value] as a byte.
Returns `0` if the [Value] is not a Byte.

Use [Value.Is]([Byte]) to avoid using the
fallback as an actual value.
*/
func (v Value) Byte() byte {
	if !v.Is(Byte) {
		return charFallback
	}
	return v.byte
}

/*
Get the [Value] as a string.
Returns `""` if the [Value] is not a String.

Use [Value.Is]([String]) to avoid using the
fallback as an actual value.

Do not confuse with [Value.Stringify].
*/
func (v Value) String() string {
	if !v.Is(String) {
		return stringFallback
	}
	return v.string
}

/*
Turns any [Value] into a string with
indentation. Use [Value.Stringify] for
no indentation.

The passed value is the starting indentation,
usually leave at 0.
*/
func (v Value) StringifyIndented(indent int) string {
	switch v.kind {
	case Error:
		return fmt.Sprintf("error(%v)", v.error)
	case Null, Bool, Int, Float, String, Byte, Array, Object:
	default:
		return fmt.Sprintf("<unknown_type=%d>", v.kind)
	}

	out, err := stringifyValue(v, indent)
	if err != nil {
		return ""
	}
	return out
}

/*
Turns any [Value] into a string with no
indentation. Use [Value.StringifyIndented] for
indentation.

Do not confuse with [Value.String].
*/
func (v Value) Stringify() string {
	return v.StringifyIndented(-1)
}

/*
Get the [Value] as an error.
Returns `nil` if the [Error] is not an Error.

Use [Value.Is]([Error]) to avoid using the
fallback as an actual value.
*/
func (v Value) Error() error {
	if !v.Is(Error) {
		return nil
	}
	return v.error
}

/*
Get the length of the array/object.

Returns `-1` if the [Value] is not
an [Array] or [Object].
*/
func (v Value) Len() int {
	switch v.kind {
	case Array:
		return len(v.array)
	case Object:
		return len(v.object)
	default:
		return -1
	}
}

/*
Get a [Value] from an [Array] [Value] through
its index.

Can return [ErrNotArray] or [ErrOutOfBounds]
[Error] [Value]s.
*/
func (v Value) Get(index int) Value {
	if !v.Is(Array) {
		return newError(ErrNotArray)
	}
	if index < 0 || index > v.Len()-1 {
		return newError(ErrOutOfBounds)
	}
	return v.array[index]
}

const (
	sentinelNotObject = -1
	sentinelNotFound  = -2
)

func (v Value) indexOf(key string) int {
	if !v.Is(Object) {
		return sentinelNotObject
	}
	for i, f := range v.object {
		if f.Key == key {
			return i
		}
	}
	return sentinelNotFound
}

/*
Get a [Value] from an [Object] [Value] through
its key.

Can return [ErrNotObject] or [ErrKeyNotFound]
[Error] [Value]s.
*/
func (v Value) GetMember(key string) Value {
	idx := v.indexOf(key)
	switch idx {
	case sentinelNotObject:
		return newError(ErrNotObject)
	case sentinelNotFound:
		return newError(ErrKeyNotFound)
	default:
		return v.object[idx].Value
	}
}

/*
Check if an [Object] [Value] has a certain key.

Also returns false if the [Value] is not an [Object].
*/
func (v Value) Has(key string) bool {
	return v.indexOf(key) >= 0
}

/*
Get all keys of an [Object] [Value].

Returns `nil` if the [Value] is not an [Object].
*/
func (v Value) Keys() []string {
	if !v.Is(Object) {
		return nil
	}

	var keys []string
	for _, f := range v.object {
		keys = append(keys, f.Key)
	}
	return keys
}

/*
Append a [Value] to an [Array] [Value].

Can return a [ErrNotArray].
*/
func (v *Value) PushV(child Value) (*Value, error) {
	if !v.Is(Array) {
		return nil, ErrNotArray
	}
	v.array = append(v.array, child)
	return &v.array[len(v.array)-1], nil
}

/*
Push any value to an [Array] [Value].
Uses [AnyToValue], see its description for
limitations.

Can return a [ErrNotArray].
*/
func (v *Value) Push(child any) (*Value, error) {
	return v.PushV(AnyToValue(child))
}

/*
Set a certain key of an [Object] [Value] into
a [Value]. If the key does not exist in the [Object]
then it creates a new entry.

Can return a [ErrNotObject].
*/
func (v *Value) SetV(key string, child Value) (*Value, error) {
	if !v.Is(Object) {
		return nil, ErrNotObject
	}

	idx := v.indexOf(key)
	if idx == sentinelNotFound {
		v.object = append(v.object, Field{
			Key:   key,
			Value: child,
		})
		idx = len(v.object) - 1
	} else {
		v.object[idx].Value = child
	}

	return &v.object[idx].Value, nil
}

/*
Set a certain key of an [Object] [Value] into
any value. If the key does not exist in the [Object]
then it creates a new entry.

Uses [AnyToValue], see its description for limitations.

Can return a [ErrNotObject].
*/
func (v *Value) SetMember(key string, child any) (*Value, error) {
	return v.SetV(key, AnyToValue(child))
}

/*
Remove a certain key from an [Object] [Value].

Can return [ErrNotObject] or [ErrKeyNotFound].
*/
func (v *Value) RemoveMember(key string) error {
	if !v.Is(Object) {
		return ErrNotObject
	}
	if !v.Has(key) {
		return ErrKeyNotFound
	}

	idx := v.indexOf(key)
	copy(v.object[idx:], v.object[idx+1:])
	v.object[len(v.object)-1] = Field{}
	v.object = v.object[:len(v.object)-1]
	return nil
}
