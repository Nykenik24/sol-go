package sol

import (
	"context"
	"runtime"
	"sync"

	"github.com/nykenik24/sol-go/internal/raw"
)

type Codec struct {
	ctx    context.Context
	mu     sync.Mutex
	mod    *raw.Module
	closed bool
}

/*
Create a new [Codec], which serves for unmarshaling
([Codec.Parse]) and marshaling ([Codec.Marshal]) Sol
documents.
*/
func NewCodec() *Codec {
	ctx := context.Background()

	// shouldn't fail...
	mod, err := raw.New(ctx)
	if err != nil {
		panic(err)
	}

	codec := &Codec{
		ctx:    ctx,
		mu:     sync.Mutex{},
		mod:    mod,
		closed: false,
	}

	runtime.AddCleanup(codec, func(m *raw.Module) {
		_ = m.Close(context.Background())
	}, codec.mod)

	return codec
}

/*
Close the codec, MUST call at the end of the program
(with defer in main, for example).
*/
func (c *Codec) Close() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed {
		return
	}
	// shouldn't fail...
	if err := c.mod.Close(c.ctx); err != nil {
		panic(err)
	}
	c.closed = true
}

/*
Parses a raw Sol source and returns a [Value].
*/
func (c *Codec) Parse(src []byte) (Value, error) {
	v := NewNull()
	err := c.mod.Do(c.ctx, func() error {
		rawdoc, err := c.mod.Parse(src)
		if err != nil {
			return err
		}
		defer c.mod.Free(rawdoc)

		root, err := fromRaw(c.mod, rawdoc)
		if err != nil {
			return err
		}
		v = root
		return nil
	})
	return v, err
}

/*
Marshal a [Value], essentially converting it back to
the raw source.
  - Use [Default] for nice printing.
  - Use [JSON] if you want to convert the document into JSON.
  - Use [Mini] for better transport (smaller, simpler...).
*/
func (c *Codec) Marshal(doc Value, style Style) ([]byte, error) {
	var out []byte
	err := c.mod.Do(c.ctx, func() error {
		rv, err := toRaw(c.mod, doc)
		if err != nil {
			return err
		}
		defer c.mod.Free(rv)

		s, err := c.mod.Stringify(rv, raw.Style(style))
		if err != nil {
			return ErrMarshal
		}
		out = []byte(s)
		return nil
	})
	return out, err
}
