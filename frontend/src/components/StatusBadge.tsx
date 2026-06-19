import { Badge } from "@/components/ui/badge"
import { cn } from "@/lib/utils"

interface StatusBadgeProps {
  status: string
  className?: string
}

export function StatusBadge({ status, className }: StatusBadgeProps) {
  const online = status.toUpperCase() === "ONLINE"
  return (
    <Badge
      variant="outline"
      className={cn(
        "font-mono text-xs uppercase",
        online
          ? "border-emerald-500/30 bg-emerald-500/10 text-emerald-400"
          : "border-red-500/30 bg-red-500/10 text-red-400",
        className
      )}
    >
      {status}
    </Badge>
  )
}
