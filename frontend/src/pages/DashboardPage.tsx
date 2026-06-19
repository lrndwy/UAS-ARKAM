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
import { Activity, Database, Layers, Package, Radio, Server, ShoppingCart } from "lucide-react"
import { useDashboardRealtime } from "@/hooks/useDashboardRealtime"
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card"
import { Skeleton } from "@/components/ui/skeleton"
import { StatusBadge } from "@/components/StatusBadge"
import { Badge } from "@/components/ui/badge"
import { cn } from "@/lib/utils"

const CHART_COLORS = ["#6366f1", "#22c55e", "#f59e0b", "#ef4444", "#8b5cf6"]

const statCards = [
  { key: "total_categories", label: "Categories", icon: Layers },
  { key: "total_suppliers", label: "Suppliers", icon: Server },
  { key: "total_products", label: "Products", icon: Package },
  { key: "total_transactions", label: "Transactions", icon: ShoppingCart },
  { key: "total_requests", label: "API Requests", icon: Activity },
  { key: "db_queries", label: "DB Queries", icon: Database },
] as const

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
          status === "connected" && "animate-pulse text-emerald-400",
          status === "connecting" && "text-amber-400",
          status === "disconnected" && "text-red-400"
        )}
      />
      {status === "connected" && "Live"}
      {status === "connecting" && "Connecting…"}
      {status === "disconnected" && "Reconnecting…"}
    </Badge>
  )
}

export function DashboardPage() {
  const { data, status, error, isLoading } = useDashboardRealtime()

  if (isLoading) {
    return (
      <div className="flex flex-col gap-6">
        <Skeleton className="h-10 w-64" />
        <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-3">
          {Array.from({ length: 6 }).map((_, i) => (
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
        Failed to load dashboard: {error}
      </div>
    )
  }

  if (!data) {
    return null
  }

  const infraEntries = Object.entries(data.infrastructure) as [string, string][]

  return (
    <div className="flex flex-col gap-6 sm:gap-8">
      <div className="flex flex-col gap-3 sm:flex-row sm:items-start sm:justify-between">
        <div>
          <h1 className="text-xl font-semibold tracking-tight sm:text-2xl">
            Infrastructure Dashboard
          </h1>
          <p className="text-sm text-muted-foreground">
            Statistik diperbarui secara realtime via WebSocket
          </p>
        </div>
        <LiveIndicator status={status} />
      </div>

      <section>
        <h2 className="mb-3 text-sm font-medium text-muted-foreground">Infrastructure Status</h2>
        <div className="grid grid-cols-2 gap-2 sm:flex sm:flex-wrap">
          {infraEntries.map(([key, infraStatus]) => (
            <div
              key={key}
              className="flex items-center justify-between gap-2 rounded-lg border border-border bg-card px-3 py-2 sm:justify-start"
            >
              <span className="text-xs capitalize text-muted-foreground">
                {key.replace(/_/g, " ")}
              </span>
              <StatusBadge status={infraStatus} />
            </div>
          ))}
        </div>
      </section>

      <section className="grid gap-3 sm:grid-cols-2 sm:gap-4 xl:grid-cols-3">
        {statCards.map(({ key, label, icon: Icon }) => (
          <Card key={key}>
            <CardHeader className="flex flex-row items-center justify-between pb-2">
              <CardTitle className="text-sm font-medium text-muted-foreground">{label}</CardTitle>
              <Icon className="size-4 text-muted-foreground" />
            </CardHeader>
            <CardContent>
              <p className="text-2xl font-bold tabular-nums transition-all sm:text-3xl">
                {data.stats[key].toLocaleString("id-ID")}
              </p>
            </CardContent>
          </Card>
        ))}
      </section>

      <Card>
        <CardHeader>
          <CardTitle>Current Server</CardTitle>
          <CardDescription>Backend instance handling the latest broadcast</CardDescription>
        </CardHeader>
        <CardContent className="grid gap-4 sm:grid-cols-2">
          <div>
            <p className="text-xs text-muted-foreground">Server Name</p>
            <p className="font-mono text-base font-semibold sm:text-lg">
              {data.current_server.server_name}
            </p>
          </div>
          <div>
            <p className="text-xs text-muted-foreground">Hostname</p>
            <p className="break-all font-mono text-base sm:text-lg">
              {data.current_server.hostname}
            </p>
          </div>
        </CardContent>
      </Card>

      <div className="grid gap-4 sm:gap-6 xl:grid-cols-2">
        <Card>
          <CardHeader>
            <CardTitle>Request Distribution</CardTitle>
            <CardDescription>Requests per backend server</CardDescription>
          </CardHeader>
          <CardContent className="h-64 sm:h-72">
            {data.request_distribution.length === 0 ? (
              <p className="text-sm text-muted-foreground">No request data yet</p>
            ) : (
              <ResponsiveContainer width="100%" height="100%">
                <PieChart>
                  <Pie
                    data={data.request_distribution}
                    dataKey="count"
                    nameKey="server_name"
                    cx="50%"
                    cy="50%"
                    outerRadius="70%"
                    label={({ name, percent }) =>
                      `${name ?? ""} ${((percent ?? 0) * 100).toFixed(0)}%`
                    }
                  >
                    {data.request_distribution.map((_, i) => (
                      <Cell key={i} fill={CHART_COLORS[i % CHART_COLORS.length]} />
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
            <CardTitle>Cache Analytics</CardTitle>
            <CardDescription>Redis cache HIT / MISS / NONE</CardDescription>
          </CardHeader>
          <CardContent className="h-64 sm:h-72">
            {data.cache_analytics.length === 0 ? (
              <p className="text-sm text-muted-foreground">No cache data yet</p>
            ) : (
              <ResponsiveContainer width="100%" height="100%">
                <BarChart data={data.cache_analytics}>
                  <CartesianGrid strokeDasharray="3 3" stroke="oklch(1 0 0 / 10%)" />
                  <XAxis dataKey="cache_status" stroke="oklch(0.65 0 0)" fontSize={12} />
                  <YAxis stroke="oklch(0.65 0 0)" fontSize={12} />
                  <Tooltip
                    contentStyle={{
                      background: "oklch(0.16 0.005 285)",
                      border: "1px solid oklch(1 0 0 / 10%)",
                      borderRadius: "8px",
                    }}
                  />
                  <Bar dataKey="count" fill="#6366f1" radius={[4, 4, 0, 0]} />
                </BarChart>
              </ResponsiveContainer>
            )}
          </CardContent>
        </Card>
      </div>

      <Card>
        <CardHeader>
          <CardTitle>Requests Per Hour</CardTitle>
          <CardDescription>Last 24 hours</CardDescription>
        </CardHeader>
        <CardContent className="h-64 sm:h-80">
          {data.requests_per_hour.length === 0 ? (
            <p className="text-sm text-muted-foreground">No hourly data yet</p>
          ) : (
            <ResponsiveContainer width="100%" height="100%">
              <BarChart data={data.requests_per_hour}>
                <CartesianGrid strokeDasharray="3 3" stroke="oklch(1 0 0 / 10%)" />
                <XAxis
                  dataKey="hour"
                  stroke="oklch(0.65 0 0)"
                  fontSize={11}
                  tickFormatter={(v) => {
                    const d = new Date(v)
                    return `${d.getHours()}:00`
                  }}
                />
                <YAxis stroke="oklch(0.65 0 0)" fontSize={12} />
                <Tooltip
                  contentStyle={{
                    background: "oklch(0.16 0.005 285)",
                    border: "1px solid oklch(1 0 0 / 10%)",
                    borderRadius: "8px",
                  }}
                />
                <Bar dataKey="count" fill="#22c55e" radius={[4, 4, 0, 0]} />
              </BarChart>
            </ResponsiveContainer>
          )}
        </CardContent>
      </Card>
    </div>
  )
}
