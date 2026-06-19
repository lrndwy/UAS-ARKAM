import type { ComponentType } from "react"
import {
  Bar,
  BarChart,
  CartesianGrid,
  Cell,
  Legend,
  Pie,
  PieChart,
  ResponsiveContainer,
  Tooltip,
  XAxis,
  YAxis,
} from "recharts"
import {
  Ban,
  Eye,
  Radio,
  Shield,
  ShieldAlert,
  ShieldCheck,
  ShieldOff,
} from "lucide-react"
import { useSecurityRealtime } from "@/hooks/useSecurityRealtime"
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card"
import { Skeleton } from "@/components/ui/skeleton"
import { Badge } from "@/components/ui/badge"
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table"
import { cn } from "@/lib/utils"

const SOURCE_COLORS: Record<string, string> = {
  WAF: "#6366f1",
  FAIL2BAN: "#ef4444",
  IDS: "#f59e0b",
  IPS: "#22c55e",
}

const SEVERITY_CLASS: Record<string, string> = {
  LOW: "border-zinc-500/40 text-zinc-400",
  MEDIUM: "border-amber-500/40 text-amber-400",
  HIGH: "border-orange-500/40 text-orange-400",
  CRITICAL: "border-red-500/40 text-red-400",
}

function LiveIndicator({ status }: { status: "connecting" | "connected" | "disconnected" }) {
  return (
    <Badge
      variant="outline"
      className={cn(
        "gap-1.5 font-normal",
        status === "connected" && "border-emerald-500/40 text-emerald-400",
        status === "connecting" && "border-amber-500/40 text-amber-400",
        status === "disconnected" && "border-red-500/40 text-red-400"
      )}
    >
      <Radio
        className={cn(
          "size-3",
          status === "connected" && "animate-pulse text-emerald-400"
        )}
      />
      {status === "connected" && "Live"}
      {status === "connecting" && "Connecting…"}
      {status === "disconnected" && "Reconnecting…"}
    </Badge>
  )
}

function ComponentCard({
  title,
  description,
  status,
  count,
  icon: Icon,
}: {
  title: string
  description: string
  status: string
  count?: number
  icon: ComponentType<{ className?: string }>
}) {
  const active = status === "ACTIVE"
  return (
    <Card>
      <CardHeader className="flex flex-row items-center justify-between pb-2">
        <CardTitle className="text-sm font-medium">{title}</CardTitle>
        <Icon className={cn("size-4", active ? "text-emerald-400" : "text-red-400")} />
      </CardHeader>
      <CardContent>
        <div className="flex items-center justify-between">
          <Badge variant="outline" className={active ? "border-emerald-500/40 text-emerald-400" : "border-red-500/40 text-red-400"}>
            {active ? "ACTIVE" : "OFFLINE"}
          </Badge>
          <span className="text-2xl font-bold tabular-nums">{count ?? 0}</span>
        </div>
        <p className="mt-2 text-xs text-muted-foreground">{description}</p>
      </CardContent>
    </Card>
  )
}

export function SecurityPage() {
  const { data, status, error, isLoading } = useSecurityRealtime()

  if (isLoading) {
    return (
      <div className="flex flex-col gap-6">
        <Skeleton className="h-10 w-64" />
        <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-4">
          {Array.from({ length: 4 }).map((_, i) => (
            <Skeleton key={i} className="h-28" />
          ))}
        </div>
        <Skeleton className="h-80" />
      </div>
    )
  }

  if (error && !data) {
    return (
      <div className="rounded-lg border border-destructive/30 bg-destructive/10 p-6 text-destructive">
        Failed to load security dashboard: {error}
      </div>
    )
  }

  if (!data) return null

  const sourcePie = [
    { name: "WAF", value: data.stats.waf_blocks },
    { name: "Fail2ban", value: data.stats.ssh_bans },
    { name: "IDS", value: data.stats.ids_alerts },
    { name: "IPS", value: data.stats.ips_blocks },
  ].filter((d) => d.value > 0)

  const statCards = [
    { label: "Total Events", value: data.stats.total_events, icon: Shield },
    { label: "WAF Blocks", value: data.stats.waf_blocks, icon: ShieldAlert },
    { label: "SSH Bans", value: data.stats.ssh_bans, icon: Ban },
    { label: "IDS Alerts", value: data.stats.ids_alerts, icon: Eye },
    { label: "IPS Blocks", value: data.stats.ips_blocks, icon: ShieldOff },
  ]

  return (
    <div className="flex flex-col gap-6 sm:gap-8">
      <div className="flex flex-col gap-3 sm:flex-row sm:items-start sm:justify-between">
        <div>
          <h1 className="text-xl font-semibold tracking-tight sm:text-2xl">Security Monitoring</h1>
          <p className="text-sm text-muted-foreground">
            WAF, Fail2ban, Suricata IDS/IPS — Server 1 entry point
          </p>
        </div>
        <LiveIndicator status={status} />
      </div>

      <section className="grid gap-3 sm:grid-cols-2 sm:gap-4 xl:grid-cols-4">
        <ComponentCard
          title="ModSecurity WAF"
          description="HTTP attack detection & blocking"
          status={data.components.waf.status}
          count={data.components.waf.count}
          icon={ShieldCheck}
        />
        <ComponentCard
          title="Fail2ban"
          description="SSH & WAF repeat offender bans"
          status={data.components.fail2ban.status}
          count={data.components.fail2ban.count}
          icon={Ban}
        />
        <ComponentCard
          title="Suricata IDS"
          description="Network intrusion detection"
          status={data.components.suricata_ids.status}
          count={data.components.suricata_ids.count}
          icon={Eye}
        />
        <ComponentCard
          title="Suricata IPS"
          description="Automated traffic blocking"
          status={data.components.suricata_ips.status}
          count={data.components.suricata_ips.count}
          icon={ShieldOff}
        />
      </section>

      <section className="grid gap-3 sm:grid-cols-2 sm:gap-4 lg:grid-cols-3 xl:grid-cols-5">
        {statCards.map(({ label, value, icon: Icon }) => (
          <Card key={label}>
            <CardHeader className="flex flex-row items-center justify-between pb-2">
              <CardTitle className="text-sm font-medium text-muted-foreground">{label}</CardTitle>
              <Icon className="size-4 text-muted-foreground" />
            </CardHeader>
            <CardContent>
              <p className="text-2xl font-bold tabular-nums">{value.toLocaleString("id-ID")}</p>
            </CardContent>
          </Card>
        ))}
      </section>

      <div className="grid gap-4 sm:gap-6 xl:grid-cols-2">
        <Card>
          <CardHeader>
            <CardTitle>Events by Source</CardTitle>
            <CardDescription>Distribution of security events</CardDescription>
          </CardHeader>
          <CardContent className="h-64 sm:h-72">
            {sourcePie.length === 0 ? (
              <p className="text-sm text-muted-foreground">No events yet</p>
            ) : (
              <ResponsiveContainer width="100%" height="100%">
                <PieChart>
                  <Pie data={sourcePie} dataKey="value" nameKey="name" cx="50%" cy="50%" outerRadius="70%" label>
                    {sourcePie.map((entry) => (
                      <Cell key={entry.name} fill={SOURCE_COLORS[entry.name] ?? "#6366f1"} />
                    ))}
                  </Pie>
                  <Tooltip />
                  <Legend />
                </PieChart>
              </ResponsiveContainer>
            )}
          </CardContent>
        </Card>

        <Card>
          <CardHeader>
            <CardTitle>Events Per Hour (24h)</CardTitle>
            <CardDescription>By security layer</CardDescription>
          </CardHeader>
          <CardContent className="h-64 sm:h-72">
            {data.events_per_hour.length === 0 ? (
              <p className="text-sm text-muted-foreground">No hourly data yet</p>
            ) : (
              <ResponsiveContainer width="100%" height="100%">
                <BarChart data={data.events_per_hour}>
                  <CartesianGrid strokeDasharray="3 3" stroke="oklch(1 0 0 / 10%)" />
                  <XAxis
                    dataKey="hour"
                    stroke="oklch(0.65 0 0)"
                    fontSize={10}
                    tickFormatter={(v) => {
                      const d = new Date(v)
                      return `${d.getHours()}:00`
                    }}
                  />
                  <YAxis stroke="oklch(0.65 0 0)" fontSize={12} />
                  <Tooltip />
                  <Legend />
                  <Bar dataKey="count" fill="#6366f1" radius={[4, 4, 0, 0]} />
                </BarChart>
              </ResponsiveContainer>
            )}
          </CardContent>
        </Card>
      </div>

      <div className="grid gap-4 sm:gap-6 xl:grid-cols-2">
        <Card>
          <CardHeader>
            <CardTitle>Top Attacker IPs</CardTitle>
            <CardDescription>Most frequent source addresses</CardDescription>
          </CardHeader>
          <CardContent>
            {data.top_attack_ips.length === 0 ? (
              <p className="text-sm text-muted-foreground">No attacker IPs recorded</p>
            ) : (
              <div className="overflow-x-auto">
                <Table>
                  <TableHeader>
                    <TableRow>
                      <TableHead>IP Address</TableHead>
                      <TableHead className="text-right">Events</TableHead>
                    </TableRow>
                  </TableHeader>
                  <TableBody>
                    {data.top_attack_ips.map((row) => (
                      <TableRow key={row.source_ip}>
                        <TableCell className="font-mono">{row.source_ip}</TableCell>
                        <TableCell className="text-right tabular-nums">{row.count}</TableCell>
                      </TableRow>
                    ))}
                  </TableBody>
                </Table>
              </div>
            )}
          </CardContent>
        </Card>

        <Card>
          <CardHeader>
            <CardTitle>Attack Timeline</CardTitle>
            <CardDescription>Latest security events (realtime)</CardDescription>
          </CardHeader>
          <CardContent>
            {data.recent_events.length === 0 ? (
              <p className="text-sm text-muted-foreground">No events yet — run penetration tests</p>
            ) : (
              <div className="max-h-80 overflow-x-auto overflow-y-auto">
                <Table>
                  <TableHeader>
                    <TableRow>
                      <TableHead>Time</TableHead>
                      <TableHead>Source</TableHead>
                      <TableHead>Type</TableHead>
                      <TableHead>IP</TableHead>
                      <TableHead>Severity</TableHead>
                    </TableRow>
                  </TableHeader>
                  <TableBody>
                    {data.recent_events.map((ev) => (
                      <TableRow key={ev.id}>
                        <TableCell className="whitespace-nowrap text-xs">
                          {new Date(ev.created_at).toLocaleTimeString("id-ID")}
                        </TableCell>
                        <TableCell>
                          <Badge variant="outline" style={{ borderColor: SOURCE_COLORS[ev.source] }}>
                            {ev.source}
                          </Badge>
                        </TableCell>
                        <TableCell className="text-xs">{ev.event_type}</TableCell>
                        <TableCell className="font-mono text-xs">{ev.source_ip || "—"}</TableCell>
                        <TableCell>
                          <Badge variant="outline" className={SEVERITY_CLASS[ev.severity]}>
                            {ev.severity}
                          </Badge>
                        </TableCell>
                      </TableRow>
                    ))}
                  </TableBody>
                </Table>
              </div>
            )}
          </CardContent>
        </Card>
      </div>
    </div>
  )
}
