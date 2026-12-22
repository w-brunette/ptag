# PTAG

Monólito modular em Go. O fluxo de QR Code digital permite emitir, publicar e editar uma tag sem cobrança durante os testes. A compra de NFC continua em simulação. Consulte os [requisitos](docs/requisitos.md) e a [arquitetura](docs/arquitetura.md).

## Testar o QR Code

Com o banco migrado e o servidor ativo, abra a [página inicial](http://127.0.0.1:8080/).

1. Escolha pet, produto ou outro perfil, selecione QR Code e informe o e-mail. Use dados fictícios no teste local.
2. Sem `SES_FROM` e sem `SMTP_ADDR`, abra o link privado impresso no terminal ou no console de depuração do VS Code. Ele é válido por 15 minutos e só pode ser usado uma vez. Clique em **Confirmar e continuar**.
3. Preencha o perfil, marque os campos públicos e selecione **Ver prévia da consulta** e **Publicar perfil**. O caminho avulso `/cadastro` continua sendo apenas uma demonstração.
4. Baixe o PNG ou abra o link público. Recarregue **Minhas tags** e abra o histórico da tag. Edite o perfil e consulte a revisão da primeira leitura para comparar.
5. Em **Minhas tags**, selecione **Criar outro QR Code** e escolha o modelo. O segundo perfil terá QR Code e histórico próprios na mesma conta.
6. Use **Sair** e depois [Entrar](http://127.0.0.1:8080/entrar). Informe o e-mail cadastrado e confirme o link para voltar a **Minhas tags**. A sessão dura 24 horas. Cada tag tem atalhos para **Histórico** e **Editar**.

### Ler pelo celular

Por padrão, o QR aponta para o próprio computador. Para um teste em Wi-Fi de confiança, use o IP local do computador nas duas variáveis abaixo, antes de iniciar o servidor. Substitua o endereço de exemplo pelo seu. No VS Code, inclua as variáveis no arquivo local `.env` e reinicie com F5.

```sh
export HTTP_ADDR=192.168.1.20:8080
export PUBLIC_URL=http://192.168.1.20:8080
```

Abra esse mesmo endereço no computador e leia o código com o celular na mesma rede. Ao mudar o endereço, baixe o PNG novamente. Para etiquetas definitivas, use um endereço HTTPS estável. Não use dados reais em HTTP.

### E-mail

Para usar a API do Amazon SES, configure o ambiente local ou o serviço de hospedagem. Substitua os exemplos pela região da identidade verificada, pelo remetente e pelo endereço público da aplicação.

```dotenv
AWS_REGION=us-east-1
SES_FROM=acesso@example.org
PUBLIC_URL=https://ptag.example.org
```

O SDK Go usa as credenciais do ambiente AWS. Para selecionar um perfil local, defina `AWS_PROFILE`. Na hospedagem, use uma função IAM com permissão `ses:SendEmail`. O link de confirmação deve ser acessível pelo destinatário. No terminal, exporte as variáveis antes de executar o Go. O VS Code carrega o arquivo `.env` pelo perfil PTAG.

Como alternativa, configure `SMTP_ADDR` (servidor e porta com STARTTLS), `SMTP_FROM`, `SMTP_USER` e `SMTP_PASSWORD` sem definir `SES_FROM`. Sem qualquer provedor, os links aparecem no console e devem ser usados apenas em desenvolvimento. Nunca versione credenciais ou compartilhe os links.

## Executar localmente

Use Go 1.24.4 ou superior, Node.js com npm, PostgreSQL 17 e a CLI [golang-migrate](https://github.com/golang-migrate/migrate) v4 com suporte a PostgreSQL (no macOS, `brew install golang-migrate`). Os comandos abaixo criam um banco local descartável com Docker. Execute na raiz do projeto.

```sh
docker run --name ptag-dev -d -p 127.0.0.1:5432:5432 -e POSTGRES_PASSWORD=ptag_dev -e POSTGRES_DB=ptag postgres:17
export DATABASE_URL='postgres://postgres:ptag_dev@127.0.0.1:5432/ptag?sslmode=disable'
until docker exec ptag-dev pg_isready -U postgres -d ptag -h 127.0.0.1; do sleep 1; done
migrate -path migrations -database "$DATABASE_URL" up
docker exec -i ptag-dev psql -v ON_ERROR_STOP=1 -U postgres -d ptag < examples/tag.sql
npm ci
npm run build
go run ./src/cmd/ptag
```

Abra a [página inicial](http://127.0.0.1:8080/) ou a [tag de demonstração](http://127.0.0.1:8080/t/11111111-1111-4111-8111-111111111111). A cada acesso à tag, confira o histórico com o comando abaixo.

```sh
docker exec ptag-dev psql -U postgres -d ptag -c 'SELECT * FROM tag_readings ORDER BY read_at DESC'
```

Carregue o exemplo apenas uma vez por banco novo. Em execuções posteriores, mantenha o banco ligado, defina `DATABASE_URL` e execute `go run ./src/cmd/ptag`. Use `HTTP_ADDR` para mudar o endereço. Recompile os arquivos estáticos após editar o Sass. O executável espera encontrar `src/internal/web/static` no diretório de trabalho.

## Dependências web

Use npm na raiz do projeto. O arquivo `package-lock.json` fixa as versões para instalações reproduzíveis.

- `npm ci` instala as dependências do arquivo de lock.
- `npm run build` compila o Sass com os componentes selecionados do Bootstrap e copia o HTMX para `src/internal/web/static/`.
- `npm run dev` prepara o HTMX e recompila o CSS a cada alteração no Sass. Execute em outro terminal junto com o servidor Go.

Para incluir uma biblioteca na compilação, use `npm install --save-dev --save-exact nome-do-pacote` e atualize o script de build ou os imports do Sass. Versione `package.json` e `package-lock.json`. Os arquivos gerados e `node_modules/` ficam fora do Git.

## Migrações

Execute na raiz do projeto com `DATABASE_URL` apontando para o banco desejado.

```sh
# Aplicar as versões pendentes e consultar a versão instalada
migrate -path migrations -database "$DATABASE_URL" up
migrate -path migrations -database "$DATABASE_URL" version

# Criar o próximo par de arquivos SQL
migrate create -ext sql -dir migrations -seq nome_da_alteracao
```

Para reverter uma versão em um banco descartável, use `migrate -path migrations -database "$DATABASE_URL" down 1`. **Reverter a versão 1 remove todas as seis tabelas da aplicação e seus dados.**

A versão 1 (`initial`) reúne as antigas versões 1 (`tags`) e 2 (`digital`). Antes de executar `up` em um banco existente, confira a versão e o esquema.

- Se o banco já recebeu as duas migrações antigas e o esquema corresponde ao de `initial`, execute `migrate -path migrations -database "$DATABASE_URL" force 1` uma vez. Esse comando só atualiza a versão registrada.
- Se o banco recebeu apenas `tags` ou o antigo `001_tags.sql`, aplique primeiro o SQL da antiga `000002_digital.up.sql` usando a revisão anterior do projeto. Confira o esquema antes de registrar a versão 1.

## Verificar

```sh
go test ./...
go vet ./...
TEST_DATABASE_URL="$DATABASE_URL" go test -count=1 -v ./src/internal/web
```

O teste de integração é opcional e requer um banco de desenvolvimento com permissão para criar um esquema. Ele executa `migrate up` em um esquema exclusivo e o remove ao final.
