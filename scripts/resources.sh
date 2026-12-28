#!/usr/bin/env bash
# Record PTAG host headroom in the system journal without customer data.
set -euo pipefail
disk=$(df -P /var/lib/postgresql | awk 'NR==2 {gsub("%","",$5);print $5}')
available=$(awk '/^MemAvailable:/ {print int($2/1024)}' /proc/meminfo)
rss=$(systemctl show ptag.service -p MemoryCurrent --value)
size=$(find /var/backups/ptag -name 'ptag-*.dump.age' -printf '%T@ %s\n' | sort -rn | awk 'NR==1{print $2}')
echo "disk_used_pct=$disk mem_available_mib=$available service_bytes=$rss backup_bytes=${size:-0}"
if ((disk>=80 || available<64 || ${size:-0}>=20000000)); then
  echo '<4>PTAG com pouca memória, pouco espaço em disco ou backup próximo do limite de envio.'
  exit 1
fi
