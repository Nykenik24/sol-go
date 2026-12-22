package sol

/*
Enumeration for all possible types
for Sol [Value]s.
*/
type Type uint8

const (
	// [Value] which carries an error,
	// used only internally by Sol to report
	// errors.
	Error Type = iota
	// [Value] representing lack of data.
	Null
	// [Value] which carries a boolean.
	Bool
	// [Value] which carries an integer (64-bit).
	Int
	// [Value] which carries a float (64-bit).
	Float
	// [Value] which carries a string.
	String
	// [Value] which carries a byte.
	Byte
	// [Value] which carries an array of values.
	Array
	// [Value] which carries a map of values.
	Object
)
