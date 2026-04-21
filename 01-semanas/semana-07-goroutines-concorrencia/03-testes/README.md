# Testes - Semana 07

## Cobrir

- Execucao com uma URL.
- Execucao com varias URLs.
- Limite de workers.
- Timeout ou cancelamento.
- Erro HTTP ou URL invalida.

## Ferramentas

Use `httptest.Server` para evitar depender da internet.

```bash
go test ./...
go test -race ./...
```

