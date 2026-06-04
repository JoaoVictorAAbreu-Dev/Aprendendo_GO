# Aprendendo Go

Colecao de mini projetos em Go organizada para estudo, portfolio e consulta rapida.

## Visao geral

Cada pasta em `projects/` contem um projeto independente, com `main.go`, `go.mod` e documentacao propria.

## Projetos

| Projeto | Tipo | Descricao |
| --- | --- | --- |
| `calculadora-cli` | CLI | Operacoes aritmeticas e utilitarias via flags |
| `tarefas-cli` | CLI | Gerenciamento local de tarefas com persistencia em JSON |
| `notes-api` | API | CRUD de notas em Go puro |
| `log-analyzer` | CLI | Analise de arquivos de log com estatisticas basicas |
| `workflow-runner` | CLI | Execucao concorrente de tarefas com dependencias |
| `inventory-api` | API | Controle de inventario com filtros e resumo agregado |
| `snapshot-diff` | CLI | Comparacao de diretorios por hash de arquivos |
| `event-aggregator` | CLI | Agregacao de eventos JSONL via stdin ou arquivo |
| `url-shortener` | API | Encurtador de URLs com alias, expiracao e estatisticas |

## Requisitos

- Go 1.22 ou superior

## Como executar

Entre na pasta do projeto desejado e execute:

```bash
cd projects/calculadora-cli
go run . -a 10 -b 5 -op add
```

## Estrutura

```text
.
├── README.md
└── projects
    ├── calculadora-cli
    ├── event-aggregator
    ├── inventory-api
    ├── log-analyzer
    ├── notes-api
    ├── snapshot-diff
    ├── tarefas-cli
    ├── url-shortener
    └── workflow-runner
```

## Convencoes

- Cada projeto e independente
- Cada pasta tem sua propria documentacao
- O repositorio foi pensado para facilitar estudos e demonstracoes no GitHub
