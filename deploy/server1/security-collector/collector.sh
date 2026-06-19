#!/usr/bin/env bash
# Security log collector — Server 1
# Tails WAF, Fail2ban, Suricata logs and POSTs to backend ingest API

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ENV_FILE="${ENV_FILE:-$SCRIPT_DIR/collector.env}"

if [[ -f "$ENV_FILE" ]]; then
  # shellcheck source=/dev/null
  source "$ENV_FILE"
fi

: "${INGEST_URL:=http://127.0.0.1/api/security/ingest}"
: "${INGEST_KEY:?INGEST_KEY must be set in collector.env}"
: "${POLL_INTERVAL:=5}"
: "${STATE_DIR:=/var/lib/security-collector}"

MODSEC_LOG="${MODSEC_LOG:-/var/log/nginx/modsec_audit.log}"
FAIL2BAN_LOG="${FAIL2BAN_LOG:-/var/log/fail2ban.log}"
SURICATA_LOG="${SURICATA_LOG:-/var/log/suricata/eve.json}"

mkdir -p "$STATE_DIR"

modsec_offset="$STATE_DIR/modsec.offset"
fail2ban_offset="$STATE_DIR/fail2ban.offset"
suricata_offset="$STATE_DIR/suricata.offset"

touch "$modsec_offset" "$fail2ban_offset" "$suricata_offset"
[[ -f "$MODSEC_LOG" ]] || touch "$MODSEC_LOG"
[[ -f "$FAIL2BAN_LOG" ]] || touch "$FAIL2BAN_LOG"
[[ -f "$SURICATA_LOG" ]] || touch "$SURICATA_LOG"

read_offset() { cat "$1" 2>/dev/null || echo 0; }
write_offset() { echo "$2" > "$1"; }

post_events() {
  local payload="$1"
  [[ "$payload" == "[]" ]] && return 0
  curl -sf -X POST "$INGEST_URL" \
    -H "Content-Type: application/json" \
    -H "X-Ingest-Key: $INGEST_KEY" \
    -d "{\"events\":$payload}" >/dev/null || echo "ingest failed" >&2
}

parse_modsec() {
  local offset new_offset line client msg rule
  offset=$(read_offset "$modsec_offset")
  new_offset=$(stat -c%s "$MODSEC_LOG" 2>/dev/null || echo 0)
  [[ "$new_offset" -le "$offset" ]] && return 0

  local events="["
  local first=true
  while IFS= read -r line; do
    [[ "$line" =~ \[client\ ([0-9.]+)\] ]] && client="${BASH_REMATCH[1]}" || client=""
    [[ "$line" =~ ModSecurity:\ (.*)$ ]] && msg="${BASH_REMATCH[1]}" || continue
    [[ "$line" =~ \[id\ \"([0-9]+)\"\] ]] && rule="${BASH_REMATCH[1]}" || rule="unknown"

    event_type="WAF_BLOCK"
    severity="HIGH"
    [[ "$msg" =~ [Ss][Qq][Ll] ]] && event_type="SQL_INJECTION"
    [[ "$msg" =~ [Xx][Ss][Ss] ]] && event_type="XSS"
    [[ "$msg" =~ [Tt]raversal ]] && event_type="PATH_TRAVERSAL"

    $first || events+=","
    first=false
    events+=$(jq -n \
      --arg src "WAF" --arg et "$event_type" --arg sev "$severity" \
      --arg ip "$client" --arg tgt "nginx" --arg msg "$msg (rule $rule)" \
      '{source:$src,event_type:$et,severity:$sev,source_ip:$ip,target:$tgt,message:$msg}')
  done < <(tail -c +"$((offset + 1))" "$MODSEC_LOG" 2>/dev/null | grep -i "ModSecurity" || true)

  events+="]"
  write_offset "$modsec_offset" "$new_offset"
  post_events "$events"
}

parse_fail2ban() {
  local offset new_offset
  offset=$(read_offset "$fail2ban_offset")
  new_offset=$(stat -c%s "$FAIL2BAN_LOG" 2>/dev/null || echo 0)
  [[ "$new_offset" -le "$offset" ]] && return 0

  local events="["
  local first=true
  while IFS= read -r line; do
    [[ "$line" =~ Ban\ ([0-9.]+) ]] || continue
    ip="${BASH_REMATCH[1]}"
    event_type="SSH_BAN"
    [[ "$line" =~ nginx-modsecurity ]] && event_type="WAF_BAN"

    $first || events+=","
    first=false
    events+=$(jq -n \
      --arg src "FAIL2BAN" --arg et "$event_type" --arg sev "CRITICAL" \
      --arg ip "$ip" --arg msg "$line" \
      '{source:$src,event_type:$et,severity:$sev,source_ip:$ip,target:"fail2ban",message:$msg}')
  done < <(tail -c +"$((offset + 1))" "$FAIL2BAN_LOG" 2>/dev/null | grep -i "Ban " || true)

  events+="]"
  write_offset "$fail2ban_offset" "$new_offset"
  post_events "$events"
}

parse_suricata() {
  local offset new_offset
  offset=$(read_offset "$suricata_offset")
  new_offset=$(stat -c%s "$SURICATA_LOG" 2>/dev/null || echo 0)
  [[ "$new_offset" -le "$offset" ]] && return 0

  local events="["
  local first=true
  while IFS= read -r line; do
    [[ "$line" =~ \"event_type\":\"alert\" ]] || continue
    src_ip=$(echo "$line" | jq -r '.src_ip // empty' 2>/dev/null || echo "")
    signature=$(echo "$line" | jq -r '.alert.signature // "Suricata alert"' 2>/dev/null || echo "Suricata alert")
    action=$(echo "$line" | jq -r '.alert.action // "alert"' 2>/dev/null || echo "alert")
    sid=$(echo "$line" | jq -r '.alert.signature_id // 0' 2>/dev/null || echo 0)

    source="IDS"
    event_type="NETWORK_ALERT"
    severity="MEDIUM"
    [[ "$action" == "drop" || "$action" == "reject" ]] && source="IPS" && event_type="IPS_BLOCK" && severity="HIGH"
    [[ "$signature" =~ [Pp]ort\ scan ]] && event_type="PORT_SCAN"
    [[ "$signature" =~ [Bb]rute ]] && event_type="BRUTE_FORCE"
    [[ "$signature" =~ [Ss][Qq][Ll] ]] && event_type="SQL_INJECTION"

    $first || events+=","
    first=false
    events+=$(jq -n \
      --arg src "$source" --arg et "$event_type" --arg sev "$severity" \
      --arg ip "$src_ip" --arg msg "$signature (sid:$sid)" \
      '{source:$src,event_type:$et,severity:$sev,source_ip:$ip,target:"suricata",message:$msg}')
  done < <(tail -c +"$((offset + 1))" "$SURICATA_LOG" 2>/dev/null || true)

  events+="]"
  write_offset "$suricata_offset" "$new_offset"
  post_events "$events"
}

echo "Security collector started — polling every ${POLL_INTERVAL}s"
while true; do
  parse_modsec || true
  parse_fail2ban || true
  parse_suricata || true
  sleep "$POLL_INTERVAL"
done
