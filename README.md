# Blockchain Go

Projeto de exemplo em Go que cria um blockchain simples e expõe uma interface TCP para inserir novos blocos por BPM.

## Organização

- `blockchain/blockchain.go` — lógica de blockchain, incluindo geração de blocos, validação de cadeia e substituição de cadeias.
- `main.go` — servidor TCP e interface de rede para clientes.

## Requisitos

- Go 1.26+
- Arquivo `.env` com a variável `ADDR` (por exemplo `ADDR=9000`)

## Como executar

1. Defina o endereço no `.env` ou use `ADDR` no ambiente.
2. Execute:

```bash
go run .
```

3. Conecte-se no endereço configurado e insira valores numéricos de BPM.

## Testes

Execute:

```bash
go test ./...
```

## Observações

- A aplicação cria um bloco gênesis no início.
- Cada novo BPM gera um bloco vinculado ao último bloco válido.
- O servidor faz log de eventos e mantém o histórico de blocos na memória.
