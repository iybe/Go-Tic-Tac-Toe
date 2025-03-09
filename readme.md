
# Tic-Tac-Toe

Este é um projeto de um jogo da velha (Tic-Tac-Toe) implementado em Go. O jogo permite que um jogador humano jogue contra um oponente controlado pelo computador.

## Estrutura do Projeto

- **board**: Contém a lógica do tabuleiro do jogo.
- **player**: Contém a lógica do jogador humano.
- **opponent**: Contém a lógica do oponente controlado pelo computador.
- **types**: Contém tipos e constantes utilizados em todo o projeto.

## Como Jogar

1. Clone o repositório:
    ```sh
    git clone https://github.com/seu-usuario/tic-tac-toe.git
    cd tic-tac-toe
    ```

2. Compile e execute o jogo:
    ```sh
    go run main.go
    ```

3. Siga as instruções no terminal para jogar.

## Estrutura do Código

### Board

A estrutura `Board` gerencia o estado do jogo, incluindo as posições no tabuleiro, o status do jogo e as interações entre o jogador e o oponente.

### Player

A estrutura `Player` representa o jogador humano e contém a lógica para receber a entrada do usuário e validar as jogadas.

### Opponent

A estrutura `Opponent` representa o oponente controlado pelo computador e contém a lógica para escolher jogadas válidas aleatoriamente.

## Testes

Os testes estão localizados nos arquivos `*_test.go` dentro de cada pacote. Para rodar os testes, use o comando:

```sh
go test ./...
```

## Futuras Funcionalidades

- [X] Melhorar a lógica do oponente para torná-lo desafiador.
- [ ] Adicionar suporte para diferentes tamanhos de tabuleiro (ex: 4x4, 5x5).
- [ ] Reemprimir ao inves de imprimir novamente no terminal.
- [ ] Adicionar menu.
- [ ] Adicionar níveis de dificuldade para o oponente.
- [ ] Permitir que dois jogadores humanos joguem entre si em localhost.
- [ ] Implementar uma interface gráfica para o jogo.

## Contribuição

Contribuições são bem-vindas! Sinta-se à vontade para abrir issues e pull requests.

## Licença

Este projeto está licenciado sob a licença MIT.
