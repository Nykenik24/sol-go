package raw

import (
	"context"
	_ "embed"
	"errors"
	"fmt"
	"sync"

	"github.com/tetratelabs/wazero"
	"github.com/tetratelabs/wazero/api"
	"github.com/tetratelabs/wazero/imports/wasi_snapshot_preview1"
)

//go:embed sol.wasm
var wasm []byte

// Module is one wasm instance with its own memory.
type Module struct {
	mu       sync.Mutex
	rt       wazero.Runtime
	mod      api.Module
	fns      map[string]api.Function
	ctx      context.Context // set for the duration of Do
	broken   error
	closed   bool
	closeErr error
}

var errClosed = errors.New("sol: module closed")

type trap struct{ err error }

func New(ctx context.Context) (*Module, error) {
	rt := wazero.NewRuntime(ctx)
	if _, err := wasi_snapshot_preview1.Instantiate(ctx, rt); err != nil {
		rt.Close(ctx)
		return nil, err
	}
	cfg := wazero.NewModuleConfig().WithStartFunctions("_initialize")
	mod, err := rt.InstantiateWithConfig(ctx, wasm, cfg)
	if err != nil {
		rt.Close(ctx)
		return nil, err
	}
	return &Module{rt: rt, mod: mod, fns: map[string]api.Function{}}, nil
}

func (m *Module) Close(ctx context.Context) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.closed {
		return m.closeErr
	}
	m.closed = true
	m.closeErr = m.rt.Close(ctx)
	return m.closeErr
}

// Do locks the module and runs fn. Every other method must be called inside fn,
// and no handle (Value, Array, ...) should outlive it. A wasm trap is returned
// as an error and permanently poisons the module, since its memory is suspect.
func (m *Module) Do(ctx context.Context, fn func() error) (err error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.closed {
		return errClosed
	}
	if m.broken != nil {
		return m.broken
	}
	m.ctx = ctx
	defer func() {
		m.ctx = nil
		switch r := recover().(type) {
		case nil:
		case trap:
			m.broken = fmt.Errorf("sol: module unusable: %w", r.err)
			err = m.broken
		default:
			panic(r)
		}
	}()
	return fn()
}

func (m *Module) call(name string, args ...uint64) uint64 {
	f := m.fns[name]
	if f == nil {
		if f = m.mod.ExportedFunction(name); f == nil {
			panic("sol: missing wasm export " + name)
		}
		m.fns[name] = f
	}
	res, err := f.Call(m.ctx, args...)
	if err != nil {
		panic(trap{err})
	}
	if len(res) == 0 {
		return 0
	}
	return res[0]
}

func (m *Module) read(ptr, n uint32) string {
	b, ok := m.mod.Memory().Read(ptr, n)
	if !ok {
		panic(trap{errors.New("out of range read")})
	}
	return string(b) // copies out of wasm memory
}

// cstr reads a NUL-terminated string; a null pointer gives "".
func (m *Module) cstr(ptr uint64) string {
	if ptr == 0 {
		return ""
	}
	return m.read(uint32(ptr), uint32(m.call("w_strlen", ptr)))
}

// withCString passes s to fn as a temporary C string.
func (m *Module) withCString(s []byte, fn func(ptr uint64)) error {
	for _, c := range s {
		if c == 0 {
			return errors.New("sol: string contains a NUL byte")
		}
	}
	ptr := m.call("w_alloc", uint64(len(s))+1)
	if ptr == 0 {
		return ErrOOM
	}
	defer m.call("w_dealloc", ptr)
	mem := m.mod.Memory()
	if !mem.Write(uint32(ptr), s) || !mem.WriteByte(uint32(ptr)+uint32(len(s)), 0) {
		panic(trap{errors.New("out of range write")})
	}
	fn(ptr)
	return nil
}
