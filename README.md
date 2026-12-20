# Juice Dash

Launcher de jogos para Windows com interface de console. Reúna jogos de várias lojas e pastas em uma biblioteca com capas, fundos e favoritos.

**Windows 10 e 11 • x64 • Português do Brasil • Beta**

[Como usar](#como-usar) · [Compilar](#compilar) · [Plano de evolução](ROADMAP.md) · [Relatar um problema](https://github.com/Kiel52/juice-dash/issues/new)

[Versões e downloads](https://github.com/Kiel52/juice-dash/releases) · [Controles e instruções](LEIA-ME.txt)

## Como usar

1. Execute `JuiceDash.exe` como usuário comum. Se a 0.2 ainda estiver rodando, encerre-a nas configurações antes de trocar de versão.
2. Aguarde os primeiros resultados ou abra **Adicionar**. Escolha uma pasta de jogos para incluir as subpastas ou indique diretamente um arquivo `.exe`.
3. Confira o caminho sugerido para jogos detectados automaticamente. Abra apenas arquivos que você reconhece.
4. Use **•••** para editar o nome, buscar artes por título ou ID da Steam e escolher imagens locais. Em **Configurações**, personalize a cor, o tamanho das capas e a ordenação.

A biblioteca reúne jogos já instalados. O acesso aos jogos e às conquistas continua sujeito à conta e ao launcher de cada loja.

## Versões

- [0.2 beta](https://github.com/Kiel52/juice-dash/tree/v0.2.0-beta) — primeira base para Windows, com favoritos, personalização e busca de artes. Há relatos de falhas na abertura de jogos e nos seletores.
- **0.3 beta** — foco em abertura pelo Windows, busca em segundo plano e navegação por mouse, teclado e controle. Consulte o [plano de evolução](ROADMAP.md) para acompanhar as validações pendentes.

## Compilar

Instale Go 1.23 ou superior. Na pasta do projeto, execute no PowerShell do Windows x64:

```powershell
go test ./...
go build -trimpath -ldflags="-s -w -H=windowsgui" -o JuiceDash.exe .
```

No Linux com Go instalado, use `go test ./...` e `sh build.sh`. Os testes em Linux usam substitutos para as funções nativas. Uma compilação concluída não comprova o funcionamento das janelas e dos jogos no Windows.

## Dados e privacidade

O aplicativo roda localmente em `127.0.0.1:8477`. A interface abre no Edge ou no navegador padrão. O Windows PowerShell auxilia na descoberta de jogos. A lista de fontes fica em `%APPDATA%\JuiceDash\sources.json`. Favoritos, imagens locais e preferências dependem do perfil do navegador. Não limpe os dados desse endereço se quiser preservá-los.

A busca opcional pelo nome envia títulos à Steam. As imagens são consultadas por ID na CDN da Steam e, se necessário, com metadados de SteamCMD.net. Jogos sem correspondência podem usar imagens locais. A aba de conquistas abre o perfil Steam no navegador.

## Como contribuir com os testes

Abra uma [issue](https://github.com/Kiel52/juice-dash/issues/new) com a versão do Juice Dash, versão do Windows, loja, passos para repetir o problema e mensagem de erro. Oculte seu nome de usuário, caminhos pessoais e dados de conta em capturas de tela.
