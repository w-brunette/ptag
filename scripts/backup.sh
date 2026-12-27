#!/usr/bin/env bash
# Backup do PostgreSQL do PTAG. Envio por e-mail ou Google Drive.
set -euo pipefail
umask 077
export RCLONE_CONFIG="${RCLONE_CONFIG:-/etc/ptag/backup/rclone.conf}"
password_file=${PTAG_DB_PASSWORD_FILE:-/etc/ptag/db_password}
port=${PTAG_DB_PORT:-5432}
dir=$(mktemp -d "${TMPDIR:-/tmp}/ptag-backup.XXXXXXXX")
trap 'rm -rf -- "$dir"' EXIT
trap 'echo "Falha no backup do PTAG na linha $LINENO" >&2' ERR

mode=${PTAG_BACKUP_MODE:-drive}
case "$mode" in
  email) : "${PTAG_AGE_RECIPIENT:?Informe a chave pública age}" ;;
  drive) ;;
  *) echo 'Modo de backup inválido' >&2; exit 2 ;;
esac
if [[ $mode == drive ]] && ! rclone listremotes --long | grep -Eq '^ptag-backup:[[:space:]]+crypt[[:space:]]*$'; then
  echo 'Configure ptag-backup como destino crypt no rclone.' >&2
  exit 1
fi

export PGPASSFILE="$dir/pgpass"
unset PGPASSWORD
{
  printf '127.0.0.1:%s:ptag:ptag:' "$port"
  sed 's/[\\:]/\\&/g' "$password_file"
  printf '\n'
} > "$PGPASSFILE"

name="ptag-$(date -u +%Y%m%dT%H%M%SZ).dump"
dest="ptag-backup:$name"
pg_dump -w -h 127.0.0.1 -p "$port" -U ptag -d ptag -Fc -f "$dir/$name"
pg_restore --file=/dev/null "$dir/$name"
if [[ $mode == email ]]; then
  store=${PTAG_BACKUP_DIR:-/var/backups/ptag}
  mkdir -p "$store"
  age -r "$PTAG_AGE_RECIPIENT" -o "$dir/$name.age" "$dir/$name"
  install -m 600 "$dir/$name.age" "$store/$name.age"
  find "$store" -maxdepth 1 -type f -name 'ptag-????????T??????Z.dump.age' -mmin +10080 -delete
  ptag-backup-mail "$store/$name.age"
  echo "Amazon SES aceitou o envio de $name.age"
  exit 0
fi
rclone copyto --immutable "$dir/$name" "$dest"
rclone cat "$dest" | cmp "$dir/$name" -
echo "Backup do PTAG enviado e conferido: $name"
