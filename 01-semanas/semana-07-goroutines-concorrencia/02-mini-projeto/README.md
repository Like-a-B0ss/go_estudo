# Mini-projeto - Downloader concorrente

Crie uma ferramenta que baixa ou consulta multiplas URLs com concorrencia limitada.

## Requisitos

- Receber lista de URLs.
- Limitar quantidade de workers.
- Definir timeout por request.
- Retornar status, tamanho da resposta e tempo.
- Cancelar execucao quando o contexto expirar.

## Cuidados

- Feche response body.
- Nao deixe goroutines presas.
- Separe coleta de resultado da impressao.

