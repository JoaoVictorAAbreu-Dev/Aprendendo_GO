# Notes API

API REST em Go puro para gerenciamento de notas com operacoes de CRUD.

## Recursos

- Criar notas
- Listar notas
- Consultar nota por id
- Atualizar nota
- Remover nota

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
