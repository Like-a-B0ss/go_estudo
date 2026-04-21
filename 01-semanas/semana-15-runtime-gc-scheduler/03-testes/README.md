# Testes - Semana 15

## Cobrir

- Processamento correto de eventos.
- Encerramento sem goroutines presas.
- Medicao de metricas basicas.
- Execucao com race detector.

## Comandos

```bash
go test ./...
go test -race ./...
go test -bench=. -benchmem ./...
```

