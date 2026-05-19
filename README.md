# Como Rodar o Projeto

1. Certifique-se de que o Go está instalado e configurado.
2. Execute o comando abaixo para iniciar o servidor:
   ```bash
   go run cmd/auction/main.go
   ``n
## Configuração de Tempo de Fechamento de Leilão

O tempo de fechamento automático do leilão é definido na variável `AUCTION_CLOSE_TIMEOUT` no arquivo `.env`. O valor padrão é `30s`.

Para alterar o tempo:
1. Edite o arquivo `.env`.
2. Atualize o valor da variável `AUCTION_CLOSE_TIMEOUT` com o tempo desejado (ex: `AUCTION_CLOSE_TIMEOUT=60s`)
3. Reinicie o servidor para aplicar as mudanças.