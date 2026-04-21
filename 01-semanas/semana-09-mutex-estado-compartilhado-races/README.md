# Semana 09 - Mutex, estado compartilhado e data races

## Mini-projeto

Job queue em memoria com retries e estado compartilhado seguro.

## Foco

- `sync.Mutex`, `RWMutex` e `atomic` introdutorio.
- Estado compartilhado, secao critica e invariantes.
- Data race, contencao e simplicidade.

## Checklist

- [ ] Sei proteger mapa com mutex.
- [ ] Sei usar `defer Unlock` com cuidado.
- [ ] Sei usar `-race` e interpretar saida.
- [ ] Nao uso channel quando mutex seria mais simples.
