package i18n

func init() {
	add(map[string]string{
		"unsupported apiVersion %q (expected %s)":                                   "apiVersion %q não suportada (esperado %s)",
		"invalid kind %q (expected %s)":                                             "kind %q inválido (esperado %s)",
		"projects[%d]: invalid name %q (lowercase letters, digits and hyphens)":     "projects[%d]: nome %q inválido (minúsculas, números e hífens)",
		"projects[%d]: duplicate name %q":                                           "projects[%d]: nome %q repetido",
		"projects[%d] (%s): a registry source is just the repo (no //path or @ref)": "projects[%d] (%s): a origem do registry é só o repo (sem //caminho nem @ref)",
		"projects[%d] (%s): visibility must be public or private":                   "projects[%d] (%s): visibility precisa ser public ou private",
	})
}
