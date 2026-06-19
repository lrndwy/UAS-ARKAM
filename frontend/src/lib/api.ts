import axios from "axios"
import type {
  Category,
  CategoryInput,
  DashboardResponse,
  HealthResponse,
  Product,
  ProductInput,
  ServerInfo,
  Supplier,
  SupplierInput,
  Transaction,
  TransactionInput,
} from "@/types"
import type { SecurityEvent, SecurityOverview } from "@/types/security"

const api = axios.create({
  baseURL: import.meta.env.VITE_API_BASE_URL || "http://localhost:8080/api",
  headers: { "Content-Type": "application/json" },
})

export const healthApi = {
  get: () => api.get<HealthResponse>("/health").then((r) => r.data),
  serverInfo: () => api.get<ServerInfo>("/server-info").then((r) => r.data),
}

export const dashboardApi = {
  get: () => api.get<DashboardResponse>("/dashboard").then((r) => r.data),
}

export const categoriesApi = {
  list: () => api.get<Category[]>("/categories").then((r) => r.data),
  get: (id: number) => api.get<Category>(`/categories/${id}`).then((r) => r.data),
  create: (data: CategoryInput) => api.post<Category>("/categories", data).then((r) => r.data),
  update: (id: number, data: CategoryInput) =>
    api.put<Category>(`/categories/${id}`, data).then((r) => r.data),
  delete: (id: number) => api.delete(`/categories/${id}`),
}

export const suppliersApi = {
  list: () => api.get<Supplier[]>("/suppliers").then((r) => r.data),
  get: (id: number) => api.get<Supplier>(`/suppliers/${id}`).then((r) => r.data),
  create: (data: SupplierInput) => api.post<Supplier>("/suppliers", data).then((r) => r.data),
  update: (id: number, data: SupplierInput) =>
    api.put<Supplier>(`/suppliers/${id}`, data).then((r) => r.data),
  delete: (id: number) => api.delete(`/suppliers/${id}`),
}

export const productsApi = {
  list: () => api.get<Product[]>("/products").then((r) => r.data),
  get: (id: number) => api.get<Product>(`/products/${id}`).then((r) => r.data),
  create: (data: ProductInput) => api.post<Product>("/products", data).then((r) => r.data),
  update: (id: number, data: ProductInput) =>
    api.put<Product>(`/products/${id}`, data).then((r) => r.data),
  delete: (id: number) => api.delete(`/products/${id}`),
}

export const transactionsApi = {
  list: () => api.get<Transaction[]>("/transactions").then((r) => r.data),
  get: (id: number) => api.get<Transaction>(`/transactions/${id}`).then((r) => r.data),
  create: (data: TransactionInput) =>
    api.post<Transaction>("/transactions", data).then((r) => r.data),
  update: (id: number, data: TransactionInput) =>
    api.put<Transaction>(`/transactions/${id}`, data).then((r) => r.data),
  delete: (id: number) => api.delete(`/transactions/${id}`),
}

export const securityApi = {
  overview: () => api.get<SecurityOverview>("/security/overview").then((r) => r.data),
  events: (params?: { source?: string; limit?: number; offset?: number }) =>
    api.get<SecurityEvent[]>("/security/events", { params }).then((r) => r.data),
}

export default api
