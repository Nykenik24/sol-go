package sol

/*
Replace the Value by a [Null] one.
*/
func (v *Value) SetToNull() {
	*v = NewNull()
}

/*
Replace the Value by a [Bool] one.
*/
func (v *Value) SetToBool(b bool) {
	*v = NewBool(b)
}

/*
Replace the Value by a [Int] one.
*/
func (v *Value) SetToInt(i int64) {
	*v = NewInt(i)
}

/*
Replace the Value by a [Float] one.
*/
func (v *Value) SetToFloat(f float64) {
	*v = NewFloat(f)
}

/*
Replace the Value by a [Byte] one.
*/
func (v *Value) SetToByte(c byte) {
	*v = NewByte(c)
}

/*
Replace the Value by a [String] one.
*/
func (v *Value) SetToString(s string) {
	*v = NewString(s)
}

/*
Replace the Value by a [Array] one.
*/
func (v *Value) SetToArray() {
	*v = NewArray()
}

/*
Replace the Value by a [Object] one.
*/
func (v *Value) SetToObject() {
	*v = NewObject()
}

/*
Replace the Value by a [Error] one.
*/
func (v *Value) SetToError(err error) {
	*v = newError(err)
}

/*
Replace the Value by any other.

Uses [AnyToValue], see its description for limitations.
*/
func (v *Value) SetTo(value any) {
	*v = AnyToValue(value)
}
