# Workflow Runner

Executor concorrente de workflows declarativos em JSON com dependencias entre tarefas.

## Recursos

- Validacao de estrutura e dependencias
- Execucao paralela de tarefas liberadas
- Relatorio final em JSON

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
