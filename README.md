# PTAG

Monólito modular em Go. A página inicial simula a escolha de perfil e formato em três passos, sem gerar pedidos ou cobranças. A primeira entrega cobre a consulta pública de uma tag e o registro da leitura por revisão. Consulte os [requisitos](docs/requisitos.md) e a [arquitetura](docs/arquitetura.md).

O [cadastro de demonstração](http://127.0.0.1:8080/cadastro?modelo=pet) permite experimentar o formulário e a prévia pública. O rascunho existe apenas enquanto a página está aberta, sem envio ao servidor ou alteração de uma tag.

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

Para reverter uma versão em um banco descartável, use `migrate -path migrations -database "$DATABASE_URL" down 1`. **Reverter a versão 1 remove as tags, revisões e leituras.**

Se o banco já recebeu o antigo `001_tags.sql` manualmente, confira se o esquema corresponde integralmente à versão 1 e se ainda não há versão registrada. Somente nesse caso, use `migrate -path migrations -database "$DATABASE_URL" force 1` uma vez antes de `up`. O comando apenas registra a versão, sem executar SQL de criação.

## Verificar

```sh
go test ./...
go vet ./...
TEST_DATABASE_URL="$DATABASE_URL" go test -count=1 -v ./src/internal/web
```

O teste de integração é opcional e requer um banco de desenvolvimento com permissão para criar um esquema. Ele executa `migrate up` em um esquema exclusivo e o remove ao final.
