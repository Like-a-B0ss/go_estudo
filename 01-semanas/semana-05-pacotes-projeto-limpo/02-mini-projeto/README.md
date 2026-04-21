# Mini-projeto - Refatoracao para projeto limpo

Escolha um projeto anterior e reorganize.

## Estrutura alvo

```text
cmd/app/main.go
internal/domain/
internal/app/
internal/storage/
```

## Requisitos

- `main` deve apenas montar dependencias e iniciar a aplicacao.
- Regras de negocio nao devem importar detalhes de CLI, arquivo ou HTTP.
- Pacotes devem ter nomes curtos e especificos.
- O projeto deve continuar rodando depois da refatoracao.

