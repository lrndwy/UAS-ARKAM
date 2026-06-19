import { useEffect, useRef, useState } from "react"
import type { DashboardResponse } from "@/types"

export type ConnectionStatus = "connecting" | "connected" | "disconnected"

function getDashboardWsUrl(): string {
  const base = import.meta.env.VITE_API_BASE_URL || "http://localhost:8080/api"
  const normalized = base.replace(/\/$/, "")

  if (normalized.startsWith("/")) {
    const protocol = window.location.protocol === "https:" ? "wss:" : "ws:"
    return `${protocol}//${window.location.host}${normalized}/dashboard/ws`
  }

  const url = new URL(normalized)
  url.protocol = url.protocol === "https:" ? "wss:" : "ws:"
  url.pathname = `${url.pathname.replace(/\/$/, "")}/dashboard/ws`
  return url.toString()
}

export function useDashboardRealtime() {
  const [data, setData] = useState<DashboardResponse | null>(null)
  const [status, setStatus] = useState<ConnectionStatus>("connecting")
  const [error, setError] = useState<string | null>(null)
  const wsRef = useRef<WebSocket | null>(null)
  const reconnectRef = useRef<ReturnType<typeof setTimeout> | null>(null)

  useEffect(() => {
    let active = true

    function connect() {
      if (!active) return

      setStatus("connecting")
      const ws = new WebSocket(getDashboardWsUrl())
      wsRef.current = ws

      ws.onopen = () => {
        if (!active) return
        setStatus("connected")
        setError(null)
      }

      ws.onmessage = (event) => {
        if (!active) return
        try {
          const payload = JSON.parse(event.data) as DashboardResponse
          setData(payload)
          setError(null)
        } catch {
          setError("Invalid dashboard payload")
        }
      }

      ws.onerror = () => {
        if (!active) return
        setError("WebSocket connection error")
      }

      ws.onclose = () => {
        if (!active) return
        setStatus("disconnected")
        reconnectRef.current = setTimeout(connect, 2000)
      }
    }

    connect()

    return () => {
      active = false
      if (reconnectRef.current) clearTimeout(reconnectRef.current)
      wsRef.current?.close()
    }
  }, [])

  return {
    data,
    status,
    error,
    isLoading: data === null && status === "connecting",
  }
}
