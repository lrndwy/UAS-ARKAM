import { NavLink } from "react-router-dom"
import {
  LayoutDashboard,
  FolderTree,
  Truck,
  Package,
  ArrowLeftRight,
  Server,
} from "lucide-react"
import { cn } from "@/lib/utils"
import { Separator } from "@/components/ui/separator"

const navItems = [
  { to: "/", label: "Dashboard", icon: LayoutDashboard },
  { to: "/categories", label: "Categories", icon: FolderTree },
  { to: "/suppliers", label: "Suppliers", icon: Truck },
  { to: "/products", label: "Products", icon: Package },
  { to: "/transactions", label: "Transactions", icon: ArrowLeftRight },
]

export function Sidebar() {
  return (
    <aside className="flex h-full w-64 flex-col border-r border-border bg-sidebar">
      <div className="flex items-center gap-2 px-6 py-5">
        <Server className="size-5 text-sidebar-primary" />
        <div>
          <p className="text-sm font-semibold text-sidebar-foreground">Infra Monitor</p>
          <p className="text-xs text-muted-foreground">UAS Dashboard</p>
        </div>
      </div>
      <Separator />
      <nav className="flex flex-1 flex-col gap-1 p-3">
        {navItems.map(({ to, label, icon: Icon }) => (
          <NavLink
            key={to}
            to={to}
            end={to === "/"}
            className={({ isActive }) =>
              cn(
                "flex items-center gap-3 rounded-md px-3 py-2 text-sm transition-colors",
                isActive
                  ? "bg-sidebar-accent text-sidebar-accent-foreground font-medium"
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
