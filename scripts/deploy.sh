#!/usr/bin/env bash
# Publica a versão atual do repositório no droplet de produção.
# Uso: scripts/deploy.sh            (compila, testa, migra e reinicia)
#      scripts/deploy.sh --check-credentials (consulta a versão sem publicar)
#      SKIP_TESTS=1 scripts/deploy.sh
set -Eeuo pipefail
trap 'printf "Deploy interrompido na linha %s (código %s).\n" "$LINENO" "$?" >&2' ERR

DEPLOY_HOST="${DEPLOY_HOST:-root@143.198.15.211}"
DEPLOY_KEY="${DEPLOY_KEY:-$HOME/.ssh/ptag_digitalocean_ed25519}"
DEPLOY_DOMAIN="${DEPLOY_DOMAIN:-ptag.wevb.com.br}"
TUNNEL_PORT="${TUNNEL_PORT:-15432}"
APP_DIR=/opt/ptag

cd "$(dirname "$0")/.."

remote() { ssh "${SSH_OPTS[@]}" "$DEPLOY_HOST" "$@"; }
step() { printf '\n==> %s\n' "$*"; }

case "$#:${1:-}" in
  0:) commands=(git go npm migrate ssh scp tar curl sed) ;;
  1:--check-credentials) commands=(migrate ssh sed) ;;
  *) echo "Uso: scripts/deploy.sh [--check-credentials]" >&2; exit 2 ;;
esac
step "Verificando ambiente de deploy"
for cmd in "${commands[@]}"; do
  command -v "$cmd" >/dev/null || { echo "Comando ausente: $cmd" >&2; exit 1; }
done

[[ "$TUNNEL_PORT" =~ ^[1-9][0-9]{0,4}$ ]] && (( TUNNEL_PORT <= 65535 )) || { echo "Porta inválida" >&2; exit 1; }
[[ "$DEPLOY_DOMAIN" =~ ^[a-zA-Z0-9.-]+$ ]] || { echo "Domínio inválido" >&2; exit 1; }
BUILD_DIR="$(mktemp -d /tmp/ptag-deploy.XXXXXXXX)"
SSH_OPTS=(-i "$DEPLOY_KEY" -o BatchMode=yes -o ControlPath="$BUILD_DIR/control")
cleanup() {
  ssh "${SSH_OPTS[@]}" -O exit "$DEPLOY_HOST" 2>/dev/null || true
  rm -rf "$BUILD_DIR"
}
trap cleanup EXIT

run_migration() {
  ssh "${SSH_OPTS[@]}" -M -f -N -o ExitOnForwardFailure=yes -L "$TUNNEL_PORT:127.0.0.1:5432" "$DEPLOY_HOST"
  # Keep the password out of arguments, environment variables, shell tracing and logs.
  # The private directory is also removed on failure by the EXIT trap.
  (
    umask 077
    unset PGPASSWORD
    export PGPASSFILE="$BUILD_DIR/pgpass"
    printf '127.0.0.1:%s:ptag:ptag:' "$TUNNEL_PORT" > "$PGPASSFILE"
    remote 'cat /etc/ptag/db_password' | sed 's/[\\:]/\\&/g' >> "$PGPASSFILE"
    chmod 600 "$PGPASSFILE"
    migrate -path migrations -database "postgres://ptag@127.0.0.1:${TUNNEL_PORT}/ptag?sslmode=disable" "$1"
  )
  rm -f "$BUILD_DIR/pgpass"
  ssh "${SSH_OPTS[@]}" -O exit "$DEPLOY_HOST" 2>/dev/null || true
}

if [[ "${1:-}" == --check-credentials ]]; then
  step "Validando acesso ao PostgreSQL pelo túnel de deploy"
  run_migration version
  step "Conexão validada. Nenhuma migração aplicada."
  exit 0
fi

VERSION="$(git rev-parse --short HEAD)"
STATUS="$(git status --porcelain)"
if [ -n "$STATUS" ]; then
  VERSION="${VERSION}-dirty"
  echo "Aviso: há alterações não commitadas; elas serão publicadas mesmo assim." >&2
fi
step "Preparando versão $VERSION"

step "Compilando assets web"
npm ci --loglevel=error
npm run build

if [ "${SKIP_TESTS:-0}" != "1" ]; then
  step "Executando testes"
  go vet ./...
  go test ./...
fi

step "Compilando binário linux/amd64 ($VERSION)"
GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o "$BUILD_DIR/ptag" ./src/cmd/ptag

step "Enviando arquivos para $DEPLOY_HOST"
remote "rm -rf $APP_DIR/.next && mkdir -p $APP_DIR/.next/static $APP_DIR/.next/migrations"
scp -q "${SSH_OPTS[@]}" "$BUILD_DIR/ptag" "$DEPLOY_HOST:$APP_DIR/.next/ptag"
COPYFILE_DISABLE=1 tar --no-xattrs -C src/internal/web/static -cf - . | remote "tar -C $APP_DIR/.next/static -xf -"
COPYFILE_DISABLE=1 tar --no-xattrs -C migrations -cf - . | remote "tar -C $APP_DIR/.next/migrations -xf -"

step "Aplicando migrações pendentes"
remote "rm -rf $APP_DIR/migrations && cp -r $APP_DIR/.next/migrations $APP_DIR/migrations"
run_migration up

step "Trocando a versão e reiniciando o serviço"
remote "set -e
  cd $APP_DIR
  rm -rf .prev && mkdir -p .prev/src/internal/web
  cp -p ptag .prev/ptag
  cp -p VERSION .prev/VERSION
  cp -r src/internal/web/static .prev/src/internal/web/static
  chmod 755 .next/ptag && mv .next/ptag ptag
  rm -rf src/internal/web/static && mv .next/static src/internal/web/static
  chmod -R a+rX src/internal/web/static
  echo '$VERSION' > VERSION
  rm -rf .next
  systemctl restart ptag"

step "Verificando $DEPLOY_DOMAIN"
check() {
  remote "curl -s -o /dev/null -w '%{http_code}' --resolve $DEPLOY_DOMAIN:443:127.0.0.1 https://$DEPLOY_DOMAIN/"
}
for _ in $(seq 1 10); do
  sleep 2
  CODE="$(check || true)"
  [ "$CODE" = "200" ] && break
done

if [ "$CODE" != "200" ]; then
  echo "Falha na verificação (HTTP $CODE). Restaurando a versão anterior." >&2
  remote "set -e
    cd $APP_DIR
    cp -p .prev/ptag ptag
    cp -p .prev/VERSION VERSION
    rm -rf src/internal/web/static && cp -r .prev/src/internal/web/static src/internal/web/static
    systemctl restart ptag" >&2
  echo "Migrações aplicadas NÃO foram revertidas; verifique o banco se necessário." >&2
  exit 1
fi

echo "Publicado $VERSION em https://$DEPLOY_DOMAIN"
