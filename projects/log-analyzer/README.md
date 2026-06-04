# Log Analyzer

Ferramenta em Go para analisar arquivos de log e extrair estatisticas basicas.

## O que faz

- Conta linhas
- Conta palavras
- Conta ocorrencias de `info`, `warn` e `error`
- Mostra as palavras mais frequentes

## Executar

```bash
go run . -file exemplo.log -top 10
```

