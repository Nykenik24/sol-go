package sol

/*
Enumeration for available marshaling styles.
*/
type Style uint8

const (
	// Default marshal style.
	Default Style = iota
	// Minified marshal style.
	Mini
	// JSON marshal style.
	JSON
)
