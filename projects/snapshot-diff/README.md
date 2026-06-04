# Snapshot Diff

Ferramenta em Go para comparar dois diretórios por hash de arquivo.

## O que entrega

- Arquivos adicionados
- Arquivos removidos
- Arquivos alterados
- Arquivos inalterados

## Executar

```bash
go run . -left ./old -right ./new
go run . -left ./old -right ./new -json
```

