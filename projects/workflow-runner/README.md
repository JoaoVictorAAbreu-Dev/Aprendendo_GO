# Workflow Runner

Executor em Go para workflows definidos em JSON com dependencias entre tarefas e execucao concorrente.

## Funcionalidades

- Valida tarefas e dependencias
- Agenda tarefas prontas em paralelo
- Gera relatorio final em JSON

## Exemplo de entrada

```json
{
  "tasks": [
    { "id": "build", "name": "Build", "depends": [], "steps": 2 },
    { "id": "test", "name": "Test", "depends": ["build"], "steps": 3 },
    { "id": "deploy", "name": "Deploy", "depends": ["test"], "steps": 1 }
  ]
}
```

## Executar

```bash
go run . -file workflow.json -workers 3
```

