# Event Aggregator

Agregador em Go para streams JSONL com metricas por tipo, origem e usuario.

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

- total de eventos
- soma e media de `value`
- tipo mais frequente
- contagem por `type`, `source` e `user`

