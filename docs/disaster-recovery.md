# Recuperação do PTAG após perda do servidor

Use este roteiro para reconstruir a produção em um **servidor novo e vazio**. Para testar apenas um anexo, siga a [restauração local](backup.md#restaurar-o-anexo-no-mac).

## 1. Escolha a cópia

Separe a chave privada `backup.key`, o pacote `servidor.tar.age`, o último `ptag-*.dump.age` confiável e o código da versão publicada. O nome do dump indica a data e hora em UTC. Alterações posteriores ficam fora da recuperação. Se o servidor antigo estiver acessível, interrompa as gravações e faça uma cópia final antes de prosseguir.

No Mac, abra o terminal na raiz do projeto. Use Bash e mantenha a mesma sessão. Ajuste os três primeiros valores.

```bash
export HOST=root@IP_NOVO
PASTA="$HOME/Downloads/PASTA_DE_RECUPERACAO"
DUMP="$PASTA/ptag-20261227T121643Z.dump.age"
KEY="$HOME/.config/ptag/backup.key"
SSH="$HOME/.ssh/ptag_digitalocean_ed25519"
export PATH="$(brew --prefix libpq)/bin:$PATH"
set -o pipefail
age -d -i "$KEY" "$PASTA/servidor.tar.age" | tar -tf -
age -d -i "$KEY" "$DUMP" | pg_restore --file=/dev/null
```

Confira se a lista contém ptag.env, db_password, ptag.service e a configuração do Nginx. **Pare se qualquer comando falhar.** Mantenha a chave privada no Mac.

## 2. Prepare o servidor

Crie um Debian 13 amd64 com a chave pública SSH correspondente. Confirme a identidade do servidor no primeiro acesso. Restrinja SSH ao seu IP, permita HTTP e HTTPS e mantenha o PostgreSQL fechado para a internet.

Execute no Mac. Os comandos via SSH rodam no servidor novo.

```bash
ssh -i "$SSH" "$HOST" 'apt-get update && apt-get install -y postgresql-17 nginx certbot python3-certbot-nginx'
age -d -i "$KEY" "$PASTA/servidor.tar.age" |
  ssh -i "$SSH" "$HOST" 'umask 077 && tar -C / -xf - etc/ptag/ptag.env etc/ptag/db_password etc/systemd/system/ptag.service etc/nginx/sites-available/ptag'
ssh -i "$SSH" "$HOST" 'chmod 600 /etc/ptag/{ptag.env,db_password} && systemctl enable --now postgresql'
```

## 3. Restaure o banco

O primeiro comando cria o usuário e pede a senha duas vezes. Use a senha original de `etc/ptag/db_password` do pacote recuperado, a mesma usada pela aplicação. Digite-a no prompt do PostgreSQL. Se o usuário ou o banco já existir, pare e confira o servidor de destino.

```bash
ssh -t -i "$SSH" "$HOST" 'runuser -u postgres -- createuser --pwprompt ptag'
ssh -i "$SSH" "$HOST" 'runuser -u postgres -- createdb -T template0 -O ptag ptag'
age -d -i "$KEY" "$DUMP" |
  ssh -i "$SSH" "$HOST" 'runuser -u postgres -- pg_restore --single-transaction --no-owner --no-privileges --role=ptag -d ptag'
ssh -i "$SSH" "$HOST" 'runuser -u postgres -- psql -d ptag -c "SELECT count(*) AS clientes FROM customers" -c "TABLE schema_migrations"'
```

Confira o total de clientes e se a versão das migrações corresponde ao código escolhido, com `dirty = f`. Se houver divergência, resolva antes de iniciar a aplicação.

## 4. Instale a primeira versão

Use os [pré-requisitos do deploy](../README.md#atualizar-a-produção). O deploy normal exige uma versão anterior para fazer a troca. Na primeira instalação, compile e copie os arquivos diretamente.

```bash
git status --short
npm ci && npm run build && go vet ./... && go test ./...
BUILD=$(mktemp -d)
GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -o "$BUILD/ptag" ./src/cmd/ptag
git rev-parse --short HEAD > "$BUILD/VERSION"
COPYFILE_DISABLE=1 tar -cf - src/internal/web/static migrations -C "$BUILD" ptag VERSION |
  ssh -i "$SSH" "$HOST" 'mkdir -p /opt/ptag && tar -C /opt/ptag -xf -'
ssh -i "$SSH" "$HOST" 'systemctl daemon-reload && systemctl enable --now ptag && systemctl is-active ptag'
```

## 5. Recupere o domínio e o HTTPS

Aponte o DNS de `ptag.wevb.com.br` para o servidor novo. Confira os registros A e AAAA. Preserve o domínio para os QR Codes antigos continuarem funcionando. Quando o DNS estiver atualizado, emita o certificado antes de habilitar a configuração HTTPS recuperada.

```bash
ssh -t -i "$SSH" "$HOST" 'certbot certonly --nginx -d ptag.wevb.com.br'
ssh -i "$SSH" "$HOST" 'ln -s /etc/nginx/sites-available/ptag /etc/nginx/sites-enabled/ptag && nginx -t && systemctl reload nginx'
curl -fsS -o /dev/null -w '%{http_code}\n' https://ptag.wevb.com.br/
```

## 6. Confirme a recuperação

- [ ] A página inicial responde 200, o login chega por e-mail e a conta mostra as tags esperadas.
- [ ] Um QR Code antigo abre o perfil correto, com foto e campos públicos.
- [ ] A [rotina de backup](backup.md) foi reinstalada e uma nova cópia chegou ao destino.
- [ ] Registre o horário do dump, o horário de retorno e qualquer perda de dados identificada.

Se a aplicação falhar, consulte `journalctl -u ptag -n 50` no servidor. Preserve o backup original e evite manter dois servidores aceitando gravações.
