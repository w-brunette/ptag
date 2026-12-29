# PTAG

Monólito modular em Go. O fluxo de QR Code digital permite emitir, publicar e editar uma tag sem cobrança durante os testes. As etiquetas físicas NFC estão previstas para uma etapa futura. Consulte os [requisitos](docs/requisitos.md) e a [arquitetura](docs/arquitetura.md).

## Testar o QR Code

Com o banco migrado e o servidor ativo, abra a [página inicial](http://127.0.0.1:8080/).

1. Escolha pet, produto ou outro perfil e informe o e-mail. Use dados fictícios no teste local.
2. Sem `SES_FROM` e sem `SMTP_ADDR`, abra o link privado impresso no terminal ou no console de depuração do VS Code. Ele é válido por 15 minutos e só pode ser usado uma vez. No primeiro acesso, preencha seu nome e clique em **Criar conta e continuar**. Para uma conta existente, confirme a emissão em **Criar QR Code**.
3. Preencha o perfil, marque os campos públicos e selecione **Ver prévia da consulta** e **Publicar perfil**. O caminho avulso `/cadastro` continua sendo apenas uma demonstração.
4. Baixe o PNG ou, com o Proteção ou Proteção Plus ativo, o PDF A4 com 12 cópias do mesmo QR Code. Imprima a 100% e teste com o celular. Abra o link público. Com o plano Proteção ativo, recarregue **Minhas tags** e abra o histórico da tag. Edite o perfil e consulte a revisão da primeira leitura para comparar.
5. Em **Minhas tags**, selecione **Criar outro QR Code** e escolha o modelo. O segundo perfil terá QR Code e histórico próprios na mesma conta.
6. Use **Sair** e depois [Entrar ou criar conta](http://127.0.0.1:8080/entrar). Abra o link para acessar a **Visão geral**. No primeiro acesso, informe o nome para concluir o cadastro. Contas antigas podem adicionar o nome em **Minhas tags**. O nome aparece na navegação privada e na página inicial durante a sessão. A sessão dura 24 horas. O atalho **Histórico** abre a assinatura para contas gratuitas.

## Retiradas e devoluções

Disponível no plano Proteção ativo para produtos, equipamentos e objetos pessoais. Aplique a migração inicial antes de iniciar o servidor. O controle começa desativado em cada tag.

1. Em **Minhas tags**, escolha **Configurar retiradas** e depois **Ativar controle de retirada**. Para retirar, o perfil deve estar publicado e ativo.
2. Use o atalho **Disponível para retirada** em **Minhas tags** ou leia o QR Code e escolha **Retirada ou devolução**. Se precisar entrar, confirme o link de e-mail no mesmo navegador para voltar ao item.
3. Informe quem levou o item e, se desejar, o destino e a previsão de devolução. Clique em **Registrar retirada**. Só o titular da tag pode registrar ou consultar esses dados. A pessoa informada não precisa de conta.
4. Abra a movimentação e clique em **Confirmar devolução** quando receber o item. Mesmo com a tag pausada, o titular pode concluir a devolução em **Minhas tags**.
5. Para desativar o controle, encerre a retirada e abra **Configurações** na tela do item. O histórico fica disponível ao titular.

O prazo usa a data de Brasília. O atraso começa no dia seguinte ao prazo e aparece em **Minhas tags**. A leitura do QR Code por si só não altera a posse. As cópias impressas do mesmo código identificam uma única unidade física.

## Planos do piloto

O limite por conta é de 3 tags no gratuito e 20 no Proteção, incluindo as pausadas. O Proteção registra até 1.000 leituras por mês UTC na conta. Depois disso, as consultas públicas, os alertas e as mensagens continuam disponíveis. O gratuito inclui login sem senha, QR em PNG, consulta, edição e pausa. O Proteção inclui etiquetas em PDF e até 10 campos dinâmicos por tag. O Proteção Plus inclui os mesmos recursos com até 100 tags e 5.000 leituras mensais por conta. O controle de retiradas e devoluções, o histórico de leituras e as revisões exigem o plano Proteção ativo. O plano Proteção vale para todas as tags da conta e permite ativar alertas de leitura e mensagens privadas separadamente. O modo perdido liga ambos e exibe um aviso no perfil. Ao desligá-lo, voltam a valer as preferências individuais.

### Assinatura por Pix manual

Aplique a migração inicial com `migrate -path migrations -database "$DATABASE_URL" up`. Em **Meu plano** ou `/minhas/assinatura`, o titular contrata ou renova o Proteção por R$ 59,90 ao ano. O valor cobre a conta inteira. Não há débito automático.

Para habilitar a geração de Pix, configure `ADMIN_EMAIL` e as três variáveis abaixo no ambiente do servidor e reinicie a aplicação. Deixe as três vazias para manter a comparação dos planos sem receber pagamentos.

- `PIX_KEY` recebe a chave cadastrada no banco. Prefira uma chave aleatória, pois o código expõe a chave ao pagador. Use letras minúsculas para e-mail ou chave aleatória, somente dígitos para CPF ou CNPJ e o formato internacional com + para telefone.
- `PIX_NAME` recebe o nome do recebedor, com até 25 caracteres sem acentos.
- `PIX_CITY` recebe a cidade, com até 15 caracteres sem acentos.

Confira o recebedor e o valor no aplicativo bancário antes de divulgar a cobrança. Cada conta pode ter um pedido aberto. O cliente pode copiar o código ou ler o QR estático, avisar que pagou e acompanhar a situação. Um aviso não concede acesso. O cancelamento encerra o pedido no PTAG, mas o código estático já copiado ainda pode ser pago no banco.

Em **Administração → Pedidos Pix**, confira o crédito no extrato, o valor e o identificador do pedido (txid). Informe o identificador bancário único e a data. A confirmação registra o pagamento, atualiza a vigência e agenda os avisos em uma transação. Não registre o mesmo Pix também em Pagamentos. Uma nova assinatura inclui o restante do dia da confirmação e um ou doze meses a partir da próxima meia-noite UTC. Uma renovação antecipada soma o período ao vencimento atual. A anulação contábil não desfaz a vigência nem estorna o Pix.

### Área do cliente

A **Visão geral** (`/minhas`) mostra o resumo das tags, a situação do plano, pedidos Pix pendentes e a atividade disponível no Proteção. Selecione um indicador para abrir **Minhas tags** (`/minhas/tags`) com o filtro correspondente. Nessa página, crie QR Codes, busque por descrição, código ou responsável e abra cada tag para editar o perfil. **Meu plano** reúne as opções de assinatura.

### Painel administrativo

Aplique as migrações pendentes e configure `ADMIN_EMAIL` com um único endereço de sua confiança no ambiente do servidor. Reinicie a aplicação e entre com esse endereço pelo link de uso único. A conta administrativa abre diretamente o [painel administrativo](http://127.0.0.1:8080/admin) e não possui área de cliente própria. Em produção, configure a variável separadamente. Vazia, ela desabilita as rotas. Quem tiver acesso a uma sessão ativa dessa conta terá acesso administrativo.

- **Visão geral** resume as contas e os recebimentos. Em **Acompanhamento**, confira os avisos de Pix e as assinaturas que vencem nos próximos sete dias.
- **Clientes** em `/admin/clientes` permite procurar e-mails, filtrar planos, consultar as tags emitidas e identificar vencimentos nos próximos sete dias. Para cadastrar alguém, use **Convidar cliente**. A conta só aparece depois que o destinatário confirmar o e-mail.
- **Acessar como cliente** fica no detalhe de cada conta em **Clientes**. A sessão do administrador passa a usar as permissões do cliente em todas as abas por até 30 minutos. A faixa no topo identifica a conta. As alterações são reais. Clique em **Voltar ao painel** para encerrar o acesso ou em **Sair** para encerrar a sessão inteira.
- **Assinatura** permite ativar, renovar, alterar a data final ou cancelar o plano Proteção. A validade termina às 00h UTC da data indicada. O cancelamento mantém os QR Codes. O histórico mostra o operador e as últimas 25 alterações realizadas pelo painel.
- **Avisos** são opcionais. Ao marcar a opção, a fila envia uma confirmação da mudança e, para vigências superiores a sete dias, agenda um lembrete sete dias antes do fim. A fila ignora avisos substituídos por uma mudança mais recente.
- **Pagamentos** registra recebimentos já conferidos fora do PTAG. Informe o valor em reais sem separador de milhar, a data, o meio e uma referência única. A anulação preserva o histórico e não efetua estorno. Registrar ou anular não altera o plano. Após registrar um pagamento, ajuste a vigência do cliente na mesma tela.
- **Recebido no mês** soma os lançamentos válidos pela data de recebimento, usando o calendário de Brasília. Os clientes com pagamento são contados uma vez por mês. A tabela inclui lançamentos anulados para conferência.

- **Recebimentos** mostra o total do mês atual e os valores por cliente. Filtre pelo e-mail e pelas datas de recebimento, incluindo os dois dias selecionados. Use **Todo o período** para consultar o histórico completo. A soma inclui Pix confirmados e pagamentos manuais válidos em todas as páginas.

### Alteração manual pelo painel

No painel administrativo, abra **Clientes**, selecione a conta e altere a vigência do plano Proteção ou confirme o retorno ao gratuito. A data representa o primeiro dia fora do plano, às 00h UTC. A alteração registra o administrador responsável e permite enviar um aviso ao cliente. O lançamento manual de pagamento é uma operação separada.

Depois da alteração, recarregue **Minhas tags**. No vencimento, todas as tags da conta perdem o modo perdido, os alertas e o acesso às mensagens privadas e localizações. Os QR Codes e a edição continuam disponíveis. Retiradas em aberto e o histórico de devoluções ficam preservados, com acesso suspenso até a renovação. Somente o plano Proteção ou o teste gratuito ativo registra novas leituras. A renovação restaura o acesso ao histórico anterior, sem incluir consultas do período gratuito. A reativação restaura as preferências e o acesso às mensagens anteriores.

### Conferir alertas e mensagens

1. Abra a tag publicada em **Minhas tags**, marque **Modo perdido** e salve. A tag deve estar ativa.
2. Abra o perfil público em outra janela. O formulário aceita uma mensagem por leitura durante 30 minutos, com até 1.000 caracteres. Cada tag recebe até 12 mensagens por mês civil em UTC. O limite por IP é de cinco tentativas por minuto.
3. Para compartilhar coordenadas, marque a opção de localização e autorize o navegador em HTTPS ou localhost. Desmarcar remove as coordenadas. Também é possível enviar somente texto. As mensagens são de mão única. O visitante pode incluir um meio de contato.
4. Volte ao detalhe da tag e confira **Mensagens privadas**. O e-mail de aviso leva à área privada. Coordenadas e texto ficam no banco. Abrir o mapa compartilha as coordenadas com o OpenStreetMap. Para testes, use dados fictícios.
5. A fila agrupa avisos por tipo e tag por cinco minutos. O servidor verifica a fila a cada cinco segundos quando ocioso. Sem SES ou SMTP, o modo local escreve os avisos no terminal.

## Configuração por ambiente

O servidor lê as variáveis do processo na inicialização. O VS Code carrega o `.env` pelo perfil PTAG. No terminal, execute na raiz do projeto com um arquivo local de confiança.

```sh
# Cria o arquivo somente se ele ainda não existir
cp -n .env.example .env
# Ajuste DATABASE_URL para o seu banco antes de continuar
set -a
source ./.env
set +a
go run ./src/cmd/ptag
```

O [.env.example](.env.example) usa o banco descartável da seção **Executar localmente**. Reinicie o processo após mudar a configuração.

| Variável | Comportamento |
| --- | --- |
| `APP_ENV` | Aceita `development` (padrão) ou `production`. |
| `DATABASE_URL` | Obrigatória nos dois ambientes. |
| `HTTP_ADDR` | Endereço de escuta do Go. Padrão `127.0.0.1:8080`. |
| `PUBLIC_URL` | Origem pública sem caminho. Em desenvolvimento, usa HTTP com `HTTP_ADDR` se omitida. Para escutar em todas as interfaces, informe uma origem explícita. |
| `DB_MAX_OPEN_CONNS` | Máximo de conexões por processo. Padrão 25, mínimo 1. |
| `DB_MAX_IDLE_CONNS` | Conexões ociosas, de 0 até o limite de abertas. O padrão é o menor valor entre 5 e esse limite. |
| `LOG_LEVEL` | Aceita `debug`, `info` (padrão), `warn` ou `error`. Use `info` ou `debug` para ver links de desenvolvimento no console. |

**Produção** exige definir `APP_ENV=production` explicitamente, informar `PUBLIC_URL` com HTTPS e configurar um único provedor de e-mail. Configure o TLS no proxy ou balanceador à frente do servidor HTTP. Sem provedor, apenas o ambiente de desenvolvimento permite links no console.

### Produção em `ptag.wevb.com.br`

A URL pública do PTAG é `https://ptag.wevb.com.br`. Use o [modelo de produção](.env.production.example) nas variáveis do serviço. O servidor lê o ambiente do processo e não carrega `.env.production` automaticamente.

1. No provedor DNS de `wevb.com.br`, aponte `ptag` para o servidor ou balanceador. Mantenha os registros de verificação do SES.
2. No proxy, configure o certificado para `ptag.wevb.com.br`. O exemplo abaixo considera Nginx e Go na mesma máquina. Em outra topologia, ajuste `HTTP_ADDR` e `TRUSTED_PROXY_IP`.
3. Forneça a conexão do PostgreSQL e as credenciais do SES pelo ambiente de hospedagem. Aplique as migrações e inicie o serviço.
4. Confira se os links de acesso e os alertas usam esse domínio. Antes de imprimir, leia uma etiqueta de teste e confirme que o endereço começa com `https://ptag.wevb.com.br/t/`.

Os códigos antigos continuam apontando para a URL usada na geração. Para substituir um endereço local, baixe novamente o PNG ou PDF no ambiente de produção com a mesma tag cadastrada.

### Servidor de produção

A produção roda em um droplet Debian 13 da DigitalOcean (`143.198.15.211`), com Nginx, PostgreSQL 17 e o Go na mesma máquina.

| Item | Local no servidor |
| --- | --- |
| Binário, estáticos e migrações | `/opt/ptag` (`ptag`, `src/internal/web/static/`, `migrations/`) |
| Commit publicado | `/opt/ptag/VERSION` |
| Variáveis de ambiente | `/etc/ptag/ptag.env` (somente root) |
| Senha do banco `ptag` | `/etc/ptag/db_password` |
| Serviço | `systemctl status ptag` e `journalctl -u ptag -f` |
| [Nginx](deploy/nginx/ptag.conf) | `/etc/nginx/sites-available/ptag`, habilitado por `/etc/nginx/sites-enabled/ptag` |
| Certificado | Let's Encrypt, renovado pelo `certbot.timer` |

Para alterar uma variável, edite `/etc/ptag/ptag.env` e execute `systemctl restart ptag`.

### Atualizar a produção

Na raiz do projeto, com a chave SSH `~/.ssh/ptag_digitalocean_ed25519`, Go 1.27.5 ou superior, Node.js/npm e a CLI `migrate` instalados, execute:

```sh
scripts/deploy.sh
```

Para verificar somente o acesso do deploy ao PostgreSQL, execute `scripts/deploy.sh --check-credentials`. A opção consulta a versão das migrações sem publicar arquivos ou reiniciar o serviço.

O script executa, nesta ordem:

1. `npm ci`, `npm run build`, `go vet ./...` e `go test ./...`. Use `SKIP_TESTS=1` para pular os testes.
2. A compilação do binário para `linux/amd64`.
3. O envio do binário, dos estáticos e das migrações para `/opt/ptag/.next`.
4. As migrações pendentes, aplicadas por um túnel SSH até o PostgreSQL do servidor. A senha passa pelo SSH e é lida pela CLI via `PGPASSFILE` temporário no computador de deploy. O arquivo tem permissão 0600 em diretório privado e é removido após a migração ou na saída do script. A senha fica fora dos argumentos e dos logs.
5. A troca da versão, mantendo a anterior em `/opt/ptag/.prev`, e o reinício do serviço.
6. Uma verificação de `https://ptag.wevb.com.br/`. Se a resposta não for 200, o script restaura o binário, os estáticos e o identificador da versão anterior. Consulte o log no servidor se necessário. As migrações não são revertidas: se for preciso, use `migrate ... down 1` pelo mesmo túnel.

Faça o commit antes de publicar. Com alterações pendentes, a versão registrada recebe o sufixo `-dirty`. Para usar outro servidor ou outra chave, defina `DEPLOY_HOST`, `DEPLOY_KEY` ou `DEPLOY_DOMAIN`.

Para voltar manualmente à versão anterior no servidor:

```sh
cd /opt/ptag && cp -p .prev/ptag ptag && cp -p .prev/VERSION VERSION && rm -rf src/internal/web/static && cp -r .prev/src/internal/web/static src/internal/web/static && systemctl restart ptag
```

### Proxy HTTPS e segurança

Em produção, defina `TRUSTED_PROXY_IP` com o IP do único proxy que se conecta diretamente ao Go. O servidor HTTP deve ficar acessível apenas ao proxy. Para um Nginx na mesma máquina, com o Go em `127.0.0.1:8080`, use `TRUSTED_PROXY_IP=127.0.0.1`.

A [configuração do site](deploy/nginx/ptag.conf) contém o proxy HTTPS, o redirecionamento de HTTP e o formato do log de acesso HTTPS em `/var/log/nginx/ptag.access.log`. Os certificados, a chave privada e os arquivos auxiliares do Certbot ficam no servidor em `/etc/letsencrypt/`.

O `scripts/deploy.sh` não atualiza o Nginx. Ao alterar o site no servidor, valide com `sudo nginx -t` antes de aplicar com `sudo systemctl reload nginx`. Mantenha a cópia do projeto sincronizada com a configuração do servidor.

O Go recusa conexões HTTP para uma origem HTTPS se o proxy ou os cabeçalhos não corresponderem à configuração. Respostas HTTPS incluem HSTS por um ano. Omita a query string dos logs do proxy, pois o link de confirmação contém um código de acesso. Nos formulários, use o endereço exato definido em `PUBLIC_URL`.

Os limites usam janelas fixas de um minuto por IP e por processo. São 180 requisições no total, até 10 pedidos de link somando `/entrar` e `/acesso` e 30 confirmações. O servidor responde com HTTP 429 e `Retry-After` ao atingir o limite. A contagem reinicia com o processo. Com várias réplicas, aplique também um limite compartilhado no proxy.

Para ler segredos montados pelo ambiente de hospedagem, use `DATABASE_URL_FILE` e `SMTP_PASSWORD_FILE` no lugar de `DATABASE_URL` e `SMTP_PASSWORD`, respectivamente. Cada arquivo contém somente o valor. Restrinja a leitura ao processo da aplicação. A CLI de migrações continua usando `DATABASE_URL`. Para o SES, prefira uma função IAM. Mantenha credenciais fora do repositório.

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
SES_FROM=suporte@wevb.com.br
PUBLIC_URL=https://ptag.wevb.com.br
```

O SDK Go usa as credenciais do ambiente AWS. Para selecionar um perfil local, defina `AWS_PROFILE`. Na hospedagem, use uma função IAM com permissão `ses:SendEmail`. O link de confirmação deve ser acessível pelo destinatário. No terminal, exporte as variáveis antes de executar o Go. O VS Code carrega o arquivo `.env` pelo perfil PTAG.

Como alternativa, configure `SMTP_ADDR` (servidor e porta com STARTTLS) e `SMTP_FROM` sem definir `SES_FROM`. Se o servidor exigir autenticação, defina `SMTP_USER` e `SMTP_PASSWORD` juntos. Sem qualquer provedor, os links aparecem no console e devem ser usados apenas em desenvolvimento. Nunca versione credenciais ou compartilhe os links.

## Executar localmente

Use Go 1.27.5 ou superior, Node.js com npm, PostgreSQL 17 e a CLI [golang-migrate](https://github.com/golang-migrate/migrate) v4 com suporte a PostgreSQL (no macOS, `brew install golang-migrate`). Os comandos abaixo criam um banco local descartável com Docker. Execute na raiz do projeto.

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

Abra a [página inicial](http://127.0.0.1:8080/) ou a [tag de demonstração](http://127.0.0.1:8080/t/11111111-1111-4111-8111-111111111111). A tag de demonstração não tem titular e não gera histórico. Para conferir os registros, abra uma tag de uma conta com Proteção ativo e execute o comando abaixo.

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

A versão 1 (`000001_initial.up.sql`) cria as 14 tabelas da aplicação em um banco vazio. A migração inicial é somente de criação e não possui arquivo de reversão. Evite `down` para essa versão, pois a CLI pode remover o registro da versão sem excluir as tabelas.

A versão 1 consolidada inclui as antigas migrações 2 (acesso administrativo) e 3 (recibos de contato). Em bancos existentes, faça backup e confira o esquema antes de atualizar. Se faltar alguma dessas alterações, aplique as migrações pendentes com os arquivos da revisão anterior até a versão 3. Somente após confirmar a equivalência com o esquema consolidado, execute `migrate -path migrations -database "$DATABASE_URL" force 1` para alinhar a versão sem apagar dados.

## Verificar

```sh
go test ./...
go vet ./...
TEST_DATABASE_URL="$DATABASE_URL" go test -count=1 -v ./src/internal/web
```

O teste de integração é opcional e requer um banco de desenvolvimento com permissão para criar um esquema. Ele executa `migrate up` em um esquema exclusivo e o remove ao final.

## Backup do PostgreSQL

Consulte a [configuração do backup diário criptografado por e-mail ou Google Drive e o teste de restauração](docs/backup.md). A ativação é separada do deploy.

Em caso de perda do servidor, siga o [passo a passo de recuperação do PTAG](docs/disaster-recovery.md).
