import { NavLink } from "react-router-dom"
import {
  LayoutDashboard,
  FolderTree,
  Truck,
  Package,
  ArrowLeftRight,
  Server,
  Shield,
} from "lucide-react"
import { cn } from "@/lib/utils"
import { Separator } from "@/components/ui/separator"

const navItems = [
  { to: "/", label: "Dashboard", icon: LayoutDashboard },
  { to: "/security", label: "Security", icon: Shield },
  { to: "/categories", label: "Categories", icon: FolderTree },
  { to: "/suppliers", label: "Suppliers", icon: Truck },
  { to: "/products", label: "Products", icon: Package },
  { to: "/transactions", label: "Transactions", icon: ArrowLeftRight },
]

type SidebarProps = {
  className?: string
  onNavigate?: () => void
}

export function Sidebar({ className, onNavigate }: SidebarProps) {
  return (
    <aside
      className={cn(
        "flex h-full w-64 shrink-0 flex-col border-r border-border bg-sidebar",
        className
      )}
    >
      <div className="flex items-center gap-2 px-6 py-5">
        <Server className="size-5 text-sidebar-primary" />
        <div>
          <p className="text-sm font-semibold text-sidebar-foreground">Infra Monitor</p>
          <p className="text-xs text-muted-foreground">UAS Dashboard</p>
        </div>
      </div>
      <Separator />
      <nav className="flex flex-1 flex-col gap-1 overflow-y-auto p-3">
        {navItems.map(({ to, label, icon: Icon }) => (
          <NavLink
            key={to}
            to={to}
            end={to === "/"}
            onClick={onNavigate}
            className={({ isActive }) =>
              cn(
                "flex items-center gap-3 rounded-md px-3 py-2 text-sm transition-colors",
                isActive
                  ? "bg-sidebar-accent font-medium text-sidebar-accent-foreground"
                  : "text-muted-foreground hover:bg-sidebar-accent/50 hover:text-sidebar-foreground"
              )
            }
          >
            <Icon className="size-4 shrink-0" />
            {label}
          </NavLink>
        ))}
      </nav>
      <div className="border-t border-sidebar-border p-4">
        <p className="text-xs text-muted-foreground">4-Server Architecture Demo</p>
      </div>
    </aside>
  )
}
