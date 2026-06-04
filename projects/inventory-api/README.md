# Inventory API

API em Go puro para controle de inventario com filtros, paginação e agregacoes.

## Recursos

- CRUD de itens
- Filtro por categoria e estoque minimo
- Paginação simples
- Resumo agregado do inventario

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
