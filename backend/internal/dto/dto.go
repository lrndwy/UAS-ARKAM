package dto

type CategoryRequest struct {
	Name        string `json:"name" binding:"required"`
	Description string `json:"description"`
}

type SupplierRequest struct {
	Name         string `json:"name" binding:"required"`
	ContactEmail string `json:"contact_email"`
	Phone        string `json:"phone"`
	Address      string `json:"address"`
}

type ProductRequest struct {
	Name       string  `json:"name" binding:"required"`
	SKU        string  `json:"sku" binding:"required"`
	CategoryID uint    `json:"category_id" binding:"required"`
	SupplierID uint    `json:"supplier_id" binding:"required"`
	Price      float64 `json:"price" binding:"required"`
	Stock      int     `json:"stock"`
}

type TransactionRequest struct {
	ProductID uint   `json:"product_id" binding:"required"`
	Qty       int    `json:"qty" binding:"required,min=1"`
	Type      string `json:"type" binding:"required,oneof=IN OUT"`
	Notes     string `json:"notes"`
}

type HealthResponse struct {
	Backend string `json:"backend"`
	MySQL   string `json:"mysql"`
	Redis   string `json:"redis"`
}

type ServerInfoResponse struct {
	ServerName string `json:"server_name"`
	Hostname   string `json:"hostname"`
}

type InfrastructureStatus struct {
	Frontend   string `json:"frontend"`
	Backend1   string `json:"backend_1"`
	Backend2   string `json:"backend_2"`
	MySQL      string `json:"mysql"`
	Redis      string `json:"redis"`
	LoadBalancer string `json:"load_balancer"`
}

type StatsSummary struct {
	TotalCategories   int64 `json:"total_categories"`
	TotalSuppliers    int64 `json:"total_suppliers"`
	TotalProducts     int64 `json:"total_products"`
	TotalTransactions int64 `json:"total_transactions"`
	TotalRequests     int64 `json:"total_requests"`
	DBQueries         int64 `json:"db_queries"`
}

type DashboardResponse struct {
	Infrastructure       InfrastructureStatus       `json:"infrastructure"`
	Stats                StatsSummary               `json:"stats"`
	CurrentServer        ServerInfoResponse         `json:"current_server"`
	RequestDistribution  []RequestDistributionItem  `json:"request_distribution"`
	RequestsPerHour      []RequestsPerHourItem      `json:"requests_per_hour"`
	CacheAnalytics       []CacheAnalyticsItem       `json:"cache_analytics"`
}

type RequestDistributionItem struct {
	ServerName string `json:"server_name"`
	Count      int64  `json:"count"`
}

type RequestsPerHourItem struct {
	Hour  string `json:"hour"`
	Count int64  `json:"count"`
}

type CacheAnalyticsItem struct {
	CacheStatus string `json:"cache_status"`
	Count       int64  `json:"count"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}

type MessageResponse struct {
	Message string `json:"message"`
}
