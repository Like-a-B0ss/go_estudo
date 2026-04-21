# 06 - Erros como valor

## Objetivo

Praticar o padrao `(valor, error)`.

## Tarefas

- Crie uma funcao de divisao que retorne `(float64, error)`.
- Retorne erro quando o divisor for zero.
- No `main`, trate o erro antes de usar o resultado.
- Crie pelo menos mais uma funcao que possa falhar.

## Checklist

- [x] Sei criar erro com `errors.New` ou `fmt.Errorf`.
- [x] Sei checar `if err != nil`.
- [x] Nao uso `panic` para erro esperado.
