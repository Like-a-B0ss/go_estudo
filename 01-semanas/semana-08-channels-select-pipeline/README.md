# Semana 08 - Channels, select e coordenacao de fluxo

## Mini-projeto

Processador de arquivos concorrente com pipeline: ler, transformar, salvar e reportar.

## Foco

- Channels, buffering, fechamento e ownership.
- `select`, timeout, cancelamento e fan-in/fan-out.
- Pipeline com backpressure simples.

## Checklist

- [ ] Sei quem fecha cada channel.
- [ ] Sei usar `select` com cancelamento.
- [ ] Entendo buffer como ferramenta, nao como conserto generico.
- [ ] Consigo desenhar o fluxo do pipeline.
