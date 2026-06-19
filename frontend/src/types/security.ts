export type SecuritySource = "WAF" | "FAIL2BAN" | "IDS" | "IPS"
export type SecuritySeverity = "LOW" | "MEDIUM" | "HIGH" | "CRITICAL"

export interface SecurityComponentStatus {
  status: string
  count?: number
  extra?: number
}

export interface SecurityComponents {
  waf: SecurityComponentStatus
  fail2ban: SecurityComponentStatus
  suricata_ids: SecurityComponentStatus
  suricata_ips: SecurityComponentStatus
}

export interface SecurityStats {
  total_events: number
  waf_blocks: number
  ssh_bans: number
  ids_alerts: number
  ips_blocks: number
}

export interface SecurityEvent {
  id: number
  source: SecuritySource
  event_type: string
  severity: SecuritySeverity
  source_ip: string
  target: string
  message: string
  created_at: string
}

export interface SecurityHourlyItem {
  hour: string
  source: string
  count: number
}

export interface AttackIPItem {
  source_ip: string
  count: number
}

export interface SecurityOverview {
  components: SecurityComponents
  stats: SecurityStats
  events_per_hour: SecurityHourlyItem[]
  top_attack_ips: AttackIPItem[]
  recent_events: SecurityEvent[]
}
