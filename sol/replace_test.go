package sol

import (
	"errors"
	"testing"
)

func TestSetToSetters(t *testing.T) {
	v := NewObject()
	if _, err := v.SetMember("key", 1); err != nil {
		t.Fatal(err)
	}

	v.SetToNull()
	if !v.Is(Null) || v.Len() != -1 || v.Has("key") {
		t.Fatal("SetToNull failed")
	}

	v.SetToBool(true)
	if !v.Is(Bool) || !v.Bool() {
		t.Fatal("SetToBool failed")
	}

	v.SetToInt(-7)
	if !v.Is(Int) || v.Int() != -7 {
		t.Fatal("SetToInt failed")
	}

	v.SetToFloat(2.5)
	if !v.Is(Float) || v.Float() != 2.5 {
		t.Fatal("SetToFloat failed")
	}

	v.SetToByte('q')
	if !v.Is(Byte) || v.Byte() != 'q' {
		t.Fatal("SetToByte failed")
	}

	v.SetToString("changed")
	if !v.Is(String) || v.String() != "changed" {
		t.Fatal("SetToString failed")
	}

	v.SetToArray()
	if !v.Is(Array) || v.Len() != 0 {
		t.Fatal("SetToArray failed")
	}
	if _, err := v.Push(1); err != nil {
		t.Fatal(err)
	}
	if v.Len() != 1 || v.Get(0).Int() != 1 {
		t.Fatal("SetToArray left unusable value")
	}

	v.SetToObject()
	if !v.Is(Object) || v.Len() != 0 {
		t.Fatal("SetToObject failed")
	}
	if _, err := v.SetMember("a", "b"); err != nil {
		t.Fatal(err)
	}
	if v.GetMember("a").String() != "b" {
		t.Fatal("SetToObject left unusable value")
	}

	v.SetTo(42)
	if !v.Is(Int) || v.Int() != 42 {
		t.Fatal("SetTo value failed")
	}
	v.SetTo(FromSlice([]string{"x", "y"}))
	if !v.Is(Array) || v.Len() != 2 || v.Get(1).String() != "y" {
		t.Fatal("SetTo value array failed")
	}
	v.SetTo(struct{}{})
	if !v.IsError() || !v.Is(Error) || v.Error() == nil {
		t.Fatal("SetTo invalid value failed")
	}

	testErr := errors.New("boom")
	v.SetToError(testErr)
	if !v.IsError() || v.Error() != testErr {
		t.Fatal("SetToError failed")
	}
}
