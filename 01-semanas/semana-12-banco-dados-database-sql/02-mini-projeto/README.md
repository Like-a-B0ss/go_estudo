# Mini-projeto - API com persistencia

Expanda a API REST para persistir dados em banco.

## Requisitos

- Tabela principal com ID, campos de dominio e timestamps.
- Repository usando `database/sql`.
- Contexto em todas as queries.
- Transacao em uma operacao que altere mais de uma coisa.
- Migrations ou SQL documentado.

## Cuidados

- Feche `rows`.
- Trate `sql.ErrNoRows`.
- Nao concatene SQL com entrada do usuario.

