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

type SecurityIngestRequest struct {
	Events []SecurityEventInput `json:"events" binding:"required,min=1,dive"`
}

type SecurityEventInput struct {
	Source    string `json:"source" binding:"required,oneof=WAF FAIL2BAN IDS IPS"`
	EventType string `json:"event_type" binding:"required"`
	Severity  string `json:"severity" binding:"omitempty,oneof=LOW MEDIUM HIGH CRITICAL"`
	SourceIP  string `json:"source_ip"`
	Target    string `json:"target"`
	Message   string `json:"message"`
}

type SecurityComponentStatus struct {
	Status string `json:"status"`
	Count  int64  `json:"count,omitempty"`
	Extra  int64  `json:"extra,omitempty"`
}

type SecurityComponents struct {
	WAF         SecurityComponentStatus `json:"waf"`
	Fail2ban    SecurityComponentStatus `json:"fail2ban"`
	SuricataIDS SecurityComponentStatus `json:"suricata_ids"`
	SuricataIPS SecurityComponentStatus `json:"suricata_ips"`
}

type SecurityStats struct {
	TotalEvents int64 `json:"total_events"`
	WAFBlocks   int64 `json:"waf_blocks"`
	SSHBans     int64 `json:"ssh_bans"`
	IDSAlerts   int64 `json:"ids_alerts"`
	IPSBlocks   int64 `json:"ips_blocks"`
}

type SecurityEventDTO struct {
	ID        uint64 `json:"id"`
	Source    string `json:"source"`
	EventType string `json:"event_type"`
	Severity  string `json:"severity"`
	SourceIP  string `json:"source_ip"`
	Target    string `json:"target"`
	Message   string `json:"message"`
	CreatedAt string `json:"created_at"`
}

type SecurityOverviewResponse struct {
	Components        SecurityComponents           `json:"components"`
	Stats               SecurityStats                `json:"stats"`
	EventsPerHour       []SecurityHourlyBySourceItem `json:"events_per_hour"`
	TopAttackIPs        []AttackIPItem               `json:"top_attack_ips"`
	RecentEvents        []SecurityEventDTO           `json:"recent_events"`
}

type SecurityHourlyBySourceItem struct {
	Hour   string `json:"hour"`
	Source string `json:"source"`
	Count  int64  `json:"count"`
}

type AttackIPItem struct {
	SourceIP string `json:"source_ip"`
	Count    int64  `json:"count"`
}
