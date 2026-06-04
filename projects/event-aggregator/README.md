# Event Aggregator

Agregador em Go para streams JSONL com metricas por tipo, origem, usuario e valor.

## Formato de entrada

Uma linha por evento:

```json
{"type":"signup","user":"ana","source":"web","value":10,"timestamp":"2026-01-01T10:00:00Z"}
```

## Executar

```bash
go run . -file events.jsonl
cat events.jsonl | go run .
```

## Saida

- Total de eventos
- Soma e media de `value`
- Tipo mais frequente
- Contagem por `type`, `source` e `user`
