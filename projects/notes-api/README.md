# Notes API

API REST em Go puro para criar, listar, atualizar e remover notas.

## Rotas

- `GET /health`
- `GET /notes`
- `POST /notes`
- `GET /notes/{id}`
- `PUT /notes/{id}`
- `DELETE /notes/{id}`

## Executar

```bash
go run .
```

## Exemplo de payload

```json
{
  "title": "Estudar Go",
  "content": "Revisar net/http e JSON"
}
```

