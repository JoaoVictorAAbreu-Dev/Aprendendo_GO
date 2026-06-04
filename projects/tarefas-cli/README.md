# Tarefas CLI

Mini app em Go para adicionar, listar, concluir e remover tarefas com persistencia em JSON.

## Comandos

- `add <titulo>`
- `list`
- `done <id>`
- `delete <id>`

## Exemplo

```bash
go run . add estudar Go
go run . list
go run . done 1
```

## Armazenamento

Os dados ficam em `.data/tarefas.json`.

