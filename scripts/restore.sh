#!/usr/bin/env bash
# Recupera uma cópia do PTAG em um banco novo, sem substituir o banco ativo.
set -euo pipefail
umask 077
export RCLONE_CONFIG="${RCLONE_CONFIG:-/etc/ptag/backup/rclone.conf}"

usage() {
  echo "Uso: $0 arquivo.dump.age [banco_novo] | --list | ptag-AAAAMMDDTHHMMSSZ.dump [banco_novo]"
}

case "${1:-}" in
  -h|--help) usage; exit 0 ;;
  --list) [[ $# == 1 ]] || { usage >&2; exit 2; } ;;
  *)
    if [[ $# -gt 2 || $# == 0 ]]; then
      usage >&2
      exit 2
    fi
    if [[ $1 == *.dump.age ]]; then
      [[ -f $1 && -r $1 ]] || { echo "Anexo inacessível: $1" >&2; exit 1; }
    elif [[ ! $1 =~ ^ptag-[0-9]{8}T[0-9]{6}Z\.dump$ ]]; then
      usage >&2
      exit 2
    fi
    db=${2-ptag_verificacao}
    if [[ ! $db =~ ^[a-z][a-z0-9_]{0,62}$ ]]; then
      echo 'Nome de banco inválido. Use letras minúsculas, números e sublinhados.' >&2
      exit 2
    fi
    : "${PGHOST:?Informe o host do PostgreSQL de destino}"
    : "${PGUSER:?Informe o usuário autorizado a criar bancos}"
    ;;
esac

if [[ $1 != *.dump.age ]] && ! rclone listremotes --long | grep -Eq '^ptag-backup:[[:space:]]+crypt[[:space:]]*$'; then
  echo 'Configure ptag-backup como destino crypt no rclone.' >&2
  exit 1
fi
if [[ $1 == --list ]]; then
  rclone lsf ptag-backup: --files-only --include 'ptag-*.dump' | sort -r
  exit 0
fi

dir=$(mktemp -d "${TMPDIR:-/tmp}/ptag-restore.XXXXXXXX")
trap 'rm -rf -- "$dir"' EXIT
dump=$dir/backup.dump
if [[ $1 == *.dump.age ]]; then
  age --decrypt -i "${PTAG_AGE_KEY:-$HOME/.config/ptag/backup.key}" < "$1" > "$dump"
else
  rclone copyto "ptag-backup:$1" "$dump"
fi
pg_restore --file=/dev/null "$dump"

echo "Criando $db em $PGHOST (porta ${PGPORT:-5432}) como $PGUSER"
createdb --template=template0 "$db"
if ! pg_restore --single-transaction --no-owner --no-privileges -d "$db" "$dump"; then
  echo "Restauração revertida. O banco novo $db foi mantido para inspeção." >&2
  exit 1
fi
psql -X -v ON_ERROR_STOP=1 -d "$db" -c 'SELECT count(*) AS clientes FROM public.customers'
echo "Cópia $1 restaurada em $db."
