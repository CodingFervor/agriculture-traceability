package main

import (
	"log"
	"net/http"
	"time"
	"github.com/gin-gonic/gin"

	"github.com/CodingFervor/agriculture-traceability/internal/database"
)

func main() {
	r := gin.Default()
	r.Use(CORS())
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok", "time": time.Now().Format(time.RFC3339)})
	})

	// Public traceability query (no auth required)
	r.GET("/api/v1/trace/:code", TraceByCode)

	api := r.Group("/api/v1")
	{
		api.POST("/auth/login", Login)
		auth := api.Group("/")
		auth.Use(AuthMiddleware())
		{
			// Farms
			auth.GET("/farms", ListFarms)
			auth.POST("/farms", CreateFarm)
			auth.PUT("/farms/:id", UpdateFarm)

			// Products
			auth.GET("/products", ListProducts)
			auth.POST("/products", CreateProduct)
			auth.PUT("/products/:id", UpdateProduct)

			// Batches
			auth.GET("/batches", ListBatches)
			auth.POST("/batches", CreateBatch)
			auth.GET("/batches/:id", GetBatch)
			auth.PUT("/batches/:id/status", UpdateBatchStatus)

			// Traceability records
			auth.GET("/trace-records", ListTraceRecords)
			auth.POST("/trace-records", CreateTraceRecord)
			auth.GET("/trace-records/batch/:batch_id", GetBatchTraceChain)

			// Quality inspections
			auth.GET("/inspections", ListInspections)
			auth.POST("/inspections", CreateInspection)
			auth.PUT("/inspections/:id", UpdateInspection)

			// Cold chain logs
			auth.GET("/cold-chain", ListColdChainLogs)
			auth.POST("/cold-chain", CreateColdChainLog)

			// Certifications
			auth.GET("/certifications", ListCertifications)
			auth.POST("/certifications", CreateCertification)
			auth.PUT("/certifications/:id", UpdateCertification)

			// QR Codes
			auth.POST("/qrcode/generate", GenerateQRCode)
			auth.GET("/qrcode/batch/:batch_id", GetBatchQRCode)

			// Recalls
			auth.GET("/recalls", ListRecalls)
			auth.POST("/recalls", CreateRecall)
			auth.PUT("/recalls/:id", UpdateRecall)

			// Suppliers & Distributors
			auth.GET("/suppliers", ListSuppliers)
			auth.POST("/suppliers", CreateSupplier)
			auth.GET("/distributors", ListDistributors)
			auth.POST("/distributors", CreateDistributor)

			// Reports
			auth.GET("/reports/compliance", ComplianceReport)
			auth.GET("/reports/traceability", TraceabilityReport)
		}
	}
	log.Println("Agriculture Traceability server starting on :8080")
	addr := ":" + strconv.Itoa(8080)
	srv := &http.Server{Addr: addr, Handler: r}
	go func() {
		logger.Info("server listening", "port", 8080)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("server error", "error", err)
		}
	}()
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	logger.Info("shutting down...")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		logger.Error("forced shutdown", "error", err)
	}
	logger.Info("server exited")
}

func CORS() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET,POST,PUT,DELETE,PATCH,OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type,Authorization")
		if c.Request.Method == "OPTIONS" { c.AbortWithStatus(http.StatusNoContent); return }
		c.Next()
	}
}
func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.GetHeader("Authorization") == "" { c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"}); return }
		c.Next()
	}
}

func Login(c *gin.Context)           { c.JSON(http.StatusOK, gin.H{"message": "login"}) }
func TraceByCode(c *gin.Context)     { c.JSON(http.StatusOK, gin.H{"data": gin.H{}}) }
func ListFarms(c *gin.Context)       { c.JSON(http.StatusOK, gin.H{"data": []gin.H{}}) }
func CreateFarm(c *gin.Context)      { c.JSON(http.StatusCreated, gin.H{"message": "farm created"}) }
func UpdateFarm(c *gin.Context)      { c.JSON(http.StatusOK, gin.H{"message": "farm updated"}) }
func ListProducts(c *gin.Context)    { c.JSON(http.StatusOK, gin.H{"data": []gin.H{}}) }
func CreateProduct(c *gin.Context)   { c.JSON(http.StatusCreated, gin.H{"message": "product created"}) }
func UpdateProduct(c *gin.Context)   { c.JSON(http.StatusOK, gin.H{"message": "product updated"}) }
func ListBatches(c *gin.Context)     { c.JSON(http.StatusOK, gin.H{"data": []gin.H{}}) }
func CreateBatch(c *gin.Context)     { c.JSON(http.StatusCreated, gin.H{"message": "batch created"}) }
func GetBatch(c *gin.Context)        { c.JSON(http.StatusOK, gin.H{"data": gin.H{}}) }
func UpdateBatchStatus(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"message": "batch status updated"}) }
func ListTraceRecords(c *gin.Context)    { c.JSON(http.StatusOK, gin.H{"data": []gin.H{}}) }
func CreateTraceRecord(c *gin.Context)   { c.JSON(http.StatusCreated, gin.H{"message": "trace record created"}) }
func GetBatchTraceChain(c *gin.Context)  { c.JSON(http.StatusOK, gin.H{"data": []gin.H{}}) }
func ListInspections(c *gin.Context)     { c.JSON(http.StatusOK, gin.H{"data": []gin.H{}}) }
func CreateInspection(c *gin.Context)    { c.JSON(http.StatusCreated, gin.H{"message": "inspection created"}) }
func UpdateInspection(c *gin.Context)    { c.JSON(http.StatusOK, gin.H{"message": "inspection updated"}) }
func ListColdChainLogs(c *gin.Context)   { c.JSON(http.StatusOK, gin.H{"data": []gin.H{}}) }
func CreateColdChainLog(c *gin.Context)  { c.JSON(http.StatusCreated, gin.H{"message": "cold chain log created"}) }
func ListCertifications(c *gin.Context)  { c.JSON(http.StatusOK, gin.H{"data": []gin.H{}}) }
func CreateCertification(c *gin.Context) { c.JSON(http.StatusCreated, gin.H{"message": "certification created"}) }
func UpdateCertification(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"message": "certification updated"}) }
func GenerateQRCode(c *gin.Context)      { c.JSON(http.StatusCreated, gin.H{"message": "QR code generated"}) }
func GetBatchQRCode(c *gin.Context)      { c.JSON(http.StatusOK, gin.H{"data": gin.H{}}) }
func ListRecalls(c *gin.Context)         { c.JSON(http.StatusOK, gin.H{"data": []gin.H{}}) }
func CreateRecall(c *gin.Context)        { c.JSON(http.StatusCreated, gin.H{"message": "recall created"}) }
func UpdateRecall(c *gin.Context)        { c.JSON(http.StatusOK, gin.H{"message": "recall updated"}) }
func ListSuppliers(c *gin.Context)       { c.JSON(http.StatusOK, gin.H{"data": []gin.H{}}) }
func CreateSupplier(c *gin.Context)      { c.JSON(http.StatusCreated, gin.H{"message": "supplier created"}) }
func ListDistributors(c *gin.Context)    { c.JSON(http.StatusOK, gin.H{"data": []gin.H{}}) }
func CreateDistributor(c *gin.Context)   { c.JSON(http.StatusCreated, gin.H{"message": "distributor created"}) }
func ComplianceReport(c *gin.Context)    { c.JSON(http.StatusOK, gin.H{"data": []gin.H{}}) }
func TraceabilityReport(c *gin.Context)  { c.JSON(http.StatusOK, gin.H{"data": []gin.H{}}) }
