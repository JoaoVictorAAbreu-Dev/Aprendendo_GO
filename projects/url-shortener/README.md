# URL Shortener

Encurtador de URLs em Go com alias customizado, expiração e estatisticas basicas.

## Rotas

- `POST /api/links`
- `GET /api/links/{code}`
- `DELETE /api/links/{code}` em aberto para evolucao
- `GET /api/stats`
- `GET /health`

## Exemplo de criacao

```json
{
  "url": "https://example.com",
  "code": "docs",
  "ttl_hours": 24
}
```

## Executar

```bash
go run .
```

