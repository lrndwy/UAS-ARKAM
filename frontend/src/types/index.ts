export interface HealthResponse {
  backend: string
  mysql: string
  redis: string
}

export interface ServerInfo {
  server_name: string
  hostname: string
}

export interface InfrastructureStatus {
  frontend: string
  backend_1: string
  backend_2: string
  mysql: string
  redis: string
  load_balancer: string
}

export interface StatsSummary {
  total_categories: number
  total_suppliers: number
  total_products: number
  total_transactions: number
  total_requests: number
  db_queries: number
}

export interface RequestDistributionItem {
  server_name: string
  count: number
}

export interface RequestsPerHourItem {
  hour: string
  count: number
}

export interface CacheAnalyticsItem {
  cache_status: string
  count: number
}

export interface DashboardResponse {
  infrastructure: InfrastructureStatus
  stats: StatsSummary
  current_server: ServerInfo
  request_distribution: RequestDistributionItem[]
  requests_per_hour: RequestsPerHourItem[]
  cache_analytics: CacheAnalyticsItem[]
}

export interface Category {
  id: number
  name: string
  description: string
  created_at: string
  updated_at: string
}

export interface Supplier {
  id: number
  name: string
  contact_email: string
  phone: string
  address: string
  created_at: string
  updated_at: string
}

export interface Product {
  id: number
  name: string
  sku: string
  category_id: number
  supplier_id: number
  price: number
  stock: number
  created_at: string
  updated_at: string
  category?: Category
  supplier?: Supplier
}

export interface Transaction {
  id: number
  product_id: number
  qty: number
  type: "IN" | "OUT"
  notes: string
  created_at: string
  product?: Product
}

export type CategoryInput = Pick<Category, "name" | "description">
export type SupplierInput = Pick<Supplier, "name" | "contact_email" | "phone" | "address">
export type ProductInput = Pick<Product, "name" | "sku" | "category_id" | "supplier_id" | "price" | "stock">
export type TransactionInput = Pick<Transaction, "product_id" | "qty" | "type" | "notes">
