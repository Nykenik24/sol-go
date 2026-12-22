package sol

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"github.com/nykenik24/sol-go/internal/raw"
)

func translateRawError(err error) error {
	if errors.Is(err, raw.ErrOOM) {
		return ErrOOM
	}
	return err
}

func fromRaw(m *raw.Module, rv raw.Value) (Value, error) {
	if rv == 0 {
		return Value{}, fmt.Errorf("sol: invalid value handle")
	}

	t := m.Type(rv)
	switch t {
	case raw.Null:
		return NewNull(), nil
	case raw.Bool:
		return NewBool(m.Bool(rv)), nil
	case raw.Int:
		return NewInt(m.Int(rv)), nil
	case raw.Float:
		return NewFloat(m.Float(rv)), nil
	case raw.String:
		return NewString(m.Str(rv)), nil
	case raw.Char:
		return NewByte(m.Char(rv)), nil
	case raw.ArrayType:
		a := m.Array(rv)
		n := m.ArrayLen(a)
		items := make([]Value, n)
		for i := 0; i < n; i++ {
			item, err := fromRaw(m, m.ArrayGet(a, i))
			if err != nil {
				return Value{}, err
			}
			items[i] = item
		}
		return FromVSlice(items), nil
	case raw.ObjectType:
		o := m.Object(rv)
		n := m.ObjectLen(o)
		fields := make([]Field, n)
		for i := 0; i < n; i++ {
			e := m.ObjectEntry(o, i)
			if e == 0 {
				return Value{}, fmt.Errorf("sol: invalid object entry")
			}
			val, err := fromRaw(m, m.EntryValue(e))
			if err != nil {
				return Value{}, err
			}
			fields[i] = Field{Key: m.EntryKey(e), Value: val}
		}
		return Value{kind: Object, object: fields}, nil
	default:
		return Value{}, fmt.Errorf("sol: unknown value type %d", t)
	}
}

func toRaw(m *raw.Module, v Value) (raw.Value, error) {
	switch v.kind {
	case Null:
		rv := m.NewNull()
		if rv == 0 {
			return 0, ErrOOM
		}
		return rv, nil
	case Bool:
		rv := m.NewBool(v.boolean)
		if rv == 0 {
			return 0, ErrOOM
		}
		return rv, nil
	case Int:
		rv := m.NewInt(v.integer)
		if rv == 0 {
			return 0, ErrOOM
		}
		return rv, nil
	case Float:
		rv := m.NewFloat(v.float)
		if rv == 0 {
			return 0, ErrOOM
		}
		return rv, nil
	case String:
		rv, err := m.NewString(v.string)
		if err != nil {
			return 0, translateRawError(err)
		}
		if rv == 0 {
			return 0, ErrOOM
		}
		return rv, nil
	case Byte:
		rv := m.NewChar(v.byte)
		if rv == 0 {
			return 0, ErrOOM
		}
		return rv, nil
	case Array:
		root := m.NewArray()
		if root == 0 {
			return 0, ErrOOM
		}
		a := m.Array(root)
		for _, item := range v.array {
			child, err := toRaw(m, item)
			if err != nil {
				m.Free(root)
				return 0, err
			}
			if err := m.ArrayAppend(a, child); err != nil {
				m.Free(root)
				return 0, translateRawError(err)
			}
		}
		return root, nil
	case Object:
		root := m.NewObject()
		if root == 0 {
			return 0, ErrOOM
		}
		o := m.Object(root)
		for _, f := range v.object {
			child, err := toRaw(m, f.Value)
			if err != nil {
				m.Free(root)
				return 0, err
			}
			if err := m.ObjectSet(o, f.Key, child); err != nil {
				m.Free(root)
				return 0, translateRawError(err)
			}
		}
		return root, nil
	case Error:
		if v.error != nil {
			return 0, v.error
		}
		return 0, ErrMarshal
	default:
		return 0, ErrMarshal
	}
}

var (
	valueModMu sync.Mutex
	valueMod   *raw.Module
)

func stringifyValue(v Value, indent int) (string, error) {
	valueModMu.Lock()
	defer valueModMu.Unlock()

	if valueMod == nil {
		m, err := raw.New(context.Background())
		if err != nil {
			return "", err
		}
		valueMod = m
	}

	m := valueMod
	var out string
	err := m.Do(context.Background(), func() error {
		rv, err := toRaw(m, v)
		if err != nil {
			return err
		}
		defer m.Free(rv)
		if indent < 0 {
			out, err = m.Stringify(rv, raw.Mini)
		} else {
			out, err = m.StringifyIndent(rv, indent)
		}
		return err
	})
	if err != nil {
		_ = m.Close(context.Background())
		valueMod = nil
		return "", err
	}
	return out, nil
}
