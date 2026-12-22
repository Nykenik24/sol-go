package sol

import (
	"errors"
)

var (
	ErrOOM     = errors.New("sol: out of memory")
	ErrMarshal = errors.New("sol: marshal failed")

	// Returned if the [Value] is not an [Array] and needs to be one.
	ErrNotArray = errors.New("not an array")
	// Returned if the index was out of bounds in the [Array] (either
	// less than zero or more than the [Value.Len]() - 1).
	ErrOutOfBounds = errors.New("index out of bounds")

	// Returned if the [Value] is not an [Object] and needs to be one.
	ErrNotObject = errors.New("not an object")
	// Returned if the key was not found in the [Object].
	ErrKeyNotFound = errors.New("key not found")
)
