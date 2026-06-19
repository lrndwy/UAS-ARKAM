package main

import (
	"context"
	"log"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/uas-arkam/infrastructure-monitoring/internal/config"
	"github.com/uas-arkam/infrastructure-monitoring/internal/handler"
	"github.com/uas-arkam/infrastructure-monitoring/internal/infrastructure/mysql"
	redisinfra "github.com/uas-arkam/infrastructure-monitoring/internal/infrastructure/redis"
	"github.com/uas-arkam/infrastructure-monitoring/internal/middleware"
	"github.com/uas-arkam/infrastructure-monitoring/internal/realtime"
	"github.com/uas-arkam/infrastructure-monitoring/internal/service"
)

func main() {
	cfg := config.Load()

	rdb, err := redisinfra.NewClient(cfg.RedisAddr(), cfg.RedisPassword, cfg.CacheTTLSeconds)
	if err != nil {
		log.Fatalf("redis: %v", err)
	}

	db, err := mysql.NewDB(cfg.DSN(), rdb.Raw())
	if err != nil {
		log.Fatalf("mysql: %v", err)
	}

	cacheSvc := service.NewCacheService(rdb)

	categoryRepo := mysql.NewCategoryRepository(db)
	supplierRepo := mysql.NewSupplierRepository(db)
	productRepo := mysql.NewProductRepository(db)
	txRepo := mysql.NewTransactionRepository(db)
	logRepo := mysql.NewRequestLogRepository(db)
	securityRepo := mysql.NewSecurityEventRepository(db)

	categorySvc := service.NewCategoryService(categoryRepo, cacheSvc)
	supplierSvc := service.NewSupplierService(supplierRepo, cacheSvc)
	productSvc := service.NewProductService(productRepo, cacheSvc)
	txSvc := service.NewTransactionService(txRepo, productRepo, cacheSvc, db)
	dashboardSvc := service.NewDashboardService(
		cfg, db, rdb, cacheSvc,
		categorySvc, supplierSvc, productSvc, txSvc, logRepo,
	)

	hub := realtime.NewHub()
	broadcaster := realtime.NewBroadcaster(hub, rdb.Raw(), dashboardSvc)
	notifier := realtime.NewGinNotifier(broadcaster)
	broadcaster.Start(context.Background())

	securitySvc := service.NewSecurityService(securityRepo)
	securityHub := realtime.NewHub()
	securityBroadcaster := realtime.NewSecurityBroadcaster(securityHub, rdb.Raw(), securitySvc)
	securityBroadcaster.Start(context.Background())

	healthH := handler.NewHealthHandler(dashboardSvc)
	dashboardH := handler.NewDashboardHandler(dashboardSvc)
	dashboardWSH := handler.NewDashboardWSHandler(dashboardSvc, hub, broadcaster)
	categoryH := handler.NewCategoryHandler(categorySvc)
	supplierH := handler.NewSupplierHandler(supplierSvc)
	productH := handler.NewProductHandler(productSvc)
	txH := handler.NewTransactionHandler(txSvc)
	securityH := handler.NewSecurityHandler(cfg, securitySvc, securityBroadcaster)
	securityWSH := handler.NewSecurityWSHandler(securitySvc, securityHub, securityBroadcaster)

	r := gin.Default()
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{cfg.CORSOrigin},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization", "X-Ingest-Key"},
		AllowCredentials: true,
	}))
	r.Use(middleware.RequestLogger(cfg, logRepo, notifier))

	api := r.Group("/api")
	{
		api.GET("/health", healthH.Health)
		api.GET("/server-info", healthH.ServerInfo)
		api.GET("/dashboard", dashboardH.Get)
		api.GET("/dashboard/ws", dashboardWSH.Stream)

		api.POST("/security/ingest", securityH.Ingest)
		api.GET("/security/overview", securityH.Overview)
		api.GET("/security/events", securityH.ListEvents)
		api.GET("/security/ws", securityWSH.Stream)

		categories := api.Group("/categories")
		{
			categories.GET("", categoryH.List)
			categories.GET("/:id", categoryH.Get)
			categories.POST("", categoryH.Create)
			categories.PUT("/:id", categoryH.Update)
			categories.DELETE("/:id", categoryH.Delete)
		}

		suppliers := api.Group("/suppliers")
		{
			suppliers.GET("", supplierH.List)
			suppliers.GET("/:id", supplierH.Get)
			suppliers.POST("", supplierH.Create)
			suppliers.PUT("/:id", supplierH.Update)
			suppliers.DELETE("/:id", supplierH.Delete)
		}

		products := api.Group("/products")
		{
			products.GET("", productH.List)
			products.GET("/:id", productH.Get)
			products.POST("", productH.Create)
			products.PUT("/:id", productH.Update)
			products.DELETE("/:id", productH.Delete)
		}

		transactions := api.Group("/transactions")
		{
			transactions.GET("", txH.List)
			transactions.GET("/:id", txH.Get)
			transactions.POST("", txH.Create)
			transactions.PUT("/:id", txH.Update)
			transactions.DELETE("/:id", txH.Delete)
		}
	}

	log.Printf("Server %s listening on :%s", cfg.ServerName, cfg.Port)
	if err := r.Run(":" + cfg.Port); err != nil {
		log.Fatal(err)
	}
}
