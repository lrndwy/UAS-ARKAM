import { Outlet } from "react-router-dom"
import { Sidebar } from "./Sidebar"

export function AppShell() {
  return (
    <div className="dark flex min-h-screen bg-background text-foreground">
      <Sidebar />
      <main className="flex-1 overflow-auto">
        <div className="mx-auto max-w-7xl p-6 md:p-8">
          <Outlet />
        </div>
      </main>
    </div>
  )
}
