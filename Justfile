sol_dir := "third_party/sol" # not vendor/, which Go reserves
sol_src := env_var_or_default("SOL_SRC", sol_dir + "/src/*.c " + sol_dir + "/src/*/*.c")
sol_inc := env_var_or_default("SOL_INC", sol_dir + "/src")
zig := env_var_or_default("ZIG", "zig")
cc := env_var_or_default("CC", "cc")
out := "internal/raw/sol.wasm"

default: test

# add the library as a submodule (once)
add url:
    git submodule add {{url}} {{sol_dir}}

# build the embedded wasm module
wasm:
    {{zig}} cc -target wasm32-wasi -O2 -s -mexec-model=reactor -I{{sol_inc}} csrc/shim.c {{sol_src}} -o {{out}}

# download Go dependencies and write go.sum
deps:
    go mod tidy

test: wasm
    go test ./...

# native memory-ownership check (needs a compiler with ASan)
asan:
    mkdir -p build
    {{cc}} -g -fsanitize=address -I{{sol_inc}} -Icsrc csrc/shim_test.c {{sol_src}} -lm -o build/asan
    ./build/asan

# move to another tag or commit, rebuild and test
update ref:
    git -C {{sol_dir}} fetch --tags
    git -C {{sol_dir}} checkout {{ref}}
    {{just_executable()}} asan test

# for CI: fail if the committed wasm is stale
verify: wasm
    git diff --exit-code -- {{out}}

clean:
    rm -rf build
