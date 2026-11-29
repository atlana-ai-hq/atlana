package i18n

// ptBR maps each English message to its Brazilian Portuguese translation.
// Keep the format verbs (%s, %q, %d, %w…) in the same order. The catalog is
// split by package (pt_br_<package>.go); TestCatalogCoversCode checks that every
// message the code translates has an entry.
var ptBR = map[string]string{
	// Language-neutral formats, listed so TestCatalogCoversCode stays strict.
	"%v":            "%v",
	"schema %s: %s": "schema %s: %s",
	"schema: %v":    "schema: %v",
	"YAML: %v":      "YAML: %v",
}
