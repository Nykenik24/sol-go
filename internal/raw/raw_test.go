package raw

import (
	"context"
	"testing"
)

func TestSmoke(t *testing.T) {
	ctx := context.Background()
	m, err := New(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer m.Close(ctx)

	err = m.Do(ctx, func() error {
		doc, err := m.Parse([]byte(`{"k": [42, "hi"]}`))
		if err != nil {
			return err
		}
		defer m.Free(doc)

		e := m.ObjectEntry(m.Object(doc), 0)
		a := m.Array(m.EntryValue(e))
		if k, n, s := m.EntryKey(e), m.Int(m.ArrayGet(a, 0)), m.Str(m.ArrayGet(a, 1)); k != "k" || n != 42 || s != "hi" {
			t.Errorf("got %q %d %q", k, n, s)
		}
		if _, err := m.Parse([]byte(`[`)); err == nil {
			t.Error("expected a parse error")
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
