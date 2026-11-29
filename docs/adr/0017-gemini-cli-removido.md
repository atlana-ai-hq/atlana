# 0017. Gemini CLI removido; o Antigravity fica no lugar

## Contexto

O Antigravity, com CLI própria (`agy`), ocupa o lugar do Gemini CLI e lê skills, rules, MCP, subagents e hooks em `~/.gemini/config` (ADR 0013 e 0014). Manter os dois adaptadores dobrava código e testes, e a detecção do Gemini CLI precisava separar as duas ferramentas na mesma pasta `~/.gemini`.

## Decisão

- O adaptador `gemini` sai de `All()`, junto com o target `gemini-extension` do `atlana build`. Quem usava o Gemini CLI passa a usar `--agent antigravity`.
- Packs que citam `gemini` em `targets.include`/`exclude` continuam válidos (o schema aceita qualquer id), mas o id não instala nada.
- Entradas antigas do `gemini` no `atlana.lock` continuam desinstaláveis: os arquivos saem como antes, e os itens de config (MCP e hooks em `~/.gemini/settings.json`) viram uma nota pedindo para tirá-los à mão, porque sem o adaptador não dá para editar o arquivo com segurança.
- Os ADRs antigos ficam como estão, como registro.

## Consequências

`install --agent gemini` agora é erro de agente desconhecido. Quem tem entradas antigas deve rodar `atlana uninstall <pack> --agent gemini` e reinstalar com `--agent antigravity`.
