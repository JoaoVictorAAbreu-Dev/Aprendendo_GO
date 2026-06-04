# Snapshot Diff

Ferramenta em Go para comparar dois diretórios com base no hash dos arquivos.

## Saida

- Arquivos adicionados
- Arquivos removidos
- Arquivos alterados
- Arquivos inalterados

## Executar

```bash
go run . -left ./old -right ./new
go run . -left ./old -right ./new -json
```
