# URL Shortener

Encurtador de URLs em Go com alias customizado, expiracao e estatisticas.

## Recursos

- Criacao de links curtos
- Alias customizado
- Expiracao por tempo de vida
- Redirecionamento com contagem de cliques
- Estatisticas globais

## Rotas

- `POST /api/links`
- `GET /api/links/{code}`
- `DELETE /api/links/{code}`
- `GET /api/stats`
- `GET /health`
- `GET /r/{code}`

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
