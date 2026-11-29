package i18n

func init() {
	add(map[string]string{
		"%s.%s must be a list: %w":            "%s.%s precisa ser uma lista: %w",
		"unknown config format %q":            "formato de configuração desconhecido %q",
		"the top level must be a JSON object": "o topo precisa ser um objeto JSON",
		"content after the JSON object":       "conteúdo depois do objeto JSON",
		"invalid JSON: %w":                    "JSON inválido: %w",
		"invalid %s: %w":                      "%s inválido: %w",
		"%s must be a list: %w":               "%s precisa ser uma lista: %w",
		"%s is declared in a way atlana doesn't edit (use [%s.<name>] tables)": "%s está declarado de um jeito que o atlana não edita (use tabelas [%s.<nome>])",
		"type %T isn't supported in TOML":                                      "tipo %T não suportado em TOML",
	})
}
