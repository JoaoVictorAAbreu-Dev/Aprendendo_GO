# Tarefas CLI

Aplicacao local para controle simples de tarefas com persistencia em JSON.

## Recursos

- Criar tarefas
- Listar tarefas
- Marcar como concluida
- Remover tarefas

## Comandos

- `add <titulo>`
- `list`
- `done <id>`
- `delete <id>`

## Exemplos

```bash
go run . add estudar Go
go run . list
go run . done 1
go run . delete 1
```

## Persistencia

Os dados sao salvos em `.data/tarefas.json`.
