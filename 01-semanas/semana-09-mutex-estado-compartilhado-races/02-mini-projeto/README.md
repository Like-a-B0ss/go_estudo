# Mini-projeto - Job queue em memoria

Crie uma fila de jobs segura para concorrencia.

## Requisitos

- Adicionar job.
- Buscar proximo job pendente.
- Marcar job como concluido.
- Marcar falha e tentar novamente.
- Consultar estatisticas da fila.

## Regras

- Estado compartilhado deve estar protegido.
- Defina limite de retries.
- O detector de race deve passar.

