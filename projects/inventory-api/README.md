# Inventory API

API em Go puro para controle de inventario com filtros, paginação simples e resumo agregado.

## Rotas

- `GET /health`
- `GET /items`
- `POST /items`
- `GET /items/{id}`
- `PUT /items/{id}`
- `DELETE /items/{id}`
- `GET /summary`

## Filtros

- `category`
- `min_qty`
- `limit`
- `offset`

## Executar

```bash
go run .
```

