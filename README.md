# sol-go

A Go binding for Sol, built on top of the [Sol](https://github.com/spelis/sol) WASM implementation (also made by me in this repo).

## Usage

Create a codec with `sol.NewCodec`, and close it when done.

`Codec.Parse` parses Sol source into a `sol.Value`. Values can be changed
with methods such as `SetMember`, `Push`, and the `SetTo*` setters.

`Codec.Marshal` converts a value back into source. Use `sol.Default` for
nice output, `sol.Mini` for compact output, or `sol.JSON` for JSON.

See [main](main.go) for a small usage example.
