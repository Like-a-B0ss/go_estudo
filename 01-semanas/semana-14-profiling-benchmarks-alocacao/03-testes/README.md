# Testes - Semana 14

## Cobrir

- Testes de corretude antes da otimizacao.
- Benchmarks com dados pequenos e medios.
- Comparacao de alocacoes.
- Garantia de que a saida nao mudou.

## Comandos

```bash
go test ./...
go test -bench=. -benchmem ./...
go test -run=^$ -bench=. -cpuprofile=cpu.out ./...
```

