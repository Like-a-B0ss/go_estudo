# Testes - Semana 16

## Cobrir

- Fluxo principal fim a fim.
- Regras de dominio.
- Persistencia ou integracao principal.
- Benchmarks da parte critica.
- Verificacao final com race detector.

## Comandos

```bash
go test ./...
go test -race ./...
go test -bench=. -benchmem ./...
go test -cover ./...
```

