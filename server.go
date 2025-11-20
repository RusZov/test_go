package main

import (
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// User модель
type User struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	Name      string    `json:"name" gorm:"not null"`
	Email     string    `json:"email" gorm:"uniqueIndex;not null"`
	Age       int       `json:"age"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// UserController структура
type UserController struct {
	db *gorm.DB
}

// NewUserController конструктор
func NewUserController(db *gorm.DB) *UserController {
	return &UserController{db: db}
}

// Create создание нового пользователя
func (uc *UserController) Create(c *gin.Context) {
	var user User
	if err := c.ShouldBindJSON(&user); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result := uc.db.Create(&user)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": result.Error.Error()})
		return
	}

	c.JSON(http.StatusCreated, user)
}

// GetAll получение всех пользователей
func (uc *UserController) GetAll(c *gin.Context) {
	var users []User
	result := uc.db.Find(&users)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": result.Error.Error()})
		return
	}

	c.JSON(http.StatusOK, users)
}

// GetByID получение пользователя по ID
func (uc *UserController) GetByID(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	var user User
	result := uc.db.First(&user, id)
	if result.Error != nil {
		if result.Error == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": result.Error.Error()})
		return
	}

	c.JSON(http.StatusOK, user)
}

// Update обновление пользователя по ID
func (uc *UserController) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	var user User
	result := uc.db.First(&user, id)
	if result.Error != nil {
		if result.Error == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": result.Error.Error()})
		return
	}

	if err := c.ShouldBindJSON(&user); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	user.ID = uint(id) // Ensure the ID doesn't change
	result = uc.db.Save(&user)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": result.Error.Error()})
		return
	}

	c.JSON(http.StatusOK, user)
}

// Delete удаление пользователя по ID
func (uc *UserController) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	var user User
	result := uc.db.First(&user, id)
	if result.Error != nil {
		if result.Error == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": result.Error.Error()})
		return
	}

	result = uc.db.Delete(&user)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": result.Error.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "User deleted successfully"})
}

// HealthController структура
type HealthController struct{}

// NewHealthController конструктор
func NewHealthController() *HealthController {
	return &HealthController{}
}

// HealthCheck проверка состояния сервиса
func (hc *HealthController) HealthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":  "OK",
		"message": "Service is running",
	})
}

// Metrics структура
type Metrics struct {
	RequestCount int       `json:"request_count"`
	ErrorCount   int       `json:"error_count"`
	LastRequest  time.Time `json:"last_request"`
	Uptime       string    `json:"uptime"`
	ServerStart  time.Time `json:"server_start"`
	mutex        sync.RWMutex
}

var metrics *Metrics

// InitMetrics инициализация метрик
func InitMetrics() {
	metrics = &Metrics{
		ServerStart: time.Now(),
	}
}

// GetMetrics получение метрик
func GetMetrics() *Metrics {
	metrics.mutex.RLock()
	defer metrics.mutex.RUnlock()

	uptime := time.Since(metrics.ServerStart)

	return &Metrics{
		RequestCount: metrics.RequestCount,
		ErrorCount:   metrics.ErrorCount,
		LastRequest:  metrics.LastRequest,
		Uptime:       uptime.String(),
		ServerStart:  metrics.ServerStart,
	}
}

// IncrementRequestCount увеличение счетчика запросов
func IncrementRequestCount() {
	metrics.mutex.Lock()
	defer metrics.mutex.Unlock()

	metrics.RequestCount++
	metrics.LastRequest = time.Now()
}

// IncrementErrorCount увеличение счетчика ошибок
func IncrementErrorCount() {
	metrics.mutex.Lock()
	defer metrics.mutex.Unlock()

	metrics.ErrorCount++
}

// MetricsController структура
type MetricsController struct{}

// NewMetricsController конструктор
func NewMetricsController() *MetricsController {
	return &MetricsController{}
}

// GetMetrics получение метрик
func (mc *MetricsController) GetMetrics(c *gin.Context) {
	metrics := GetMetrics()
	c.JSON(http.StatusOK, metrics)
}

// SetupUserRoutes настройка маршрутов для пользователей
func SetupUserRoutes(r *gin.Engine, uc *UserController) {
	userRoutes := r.Group("/api/users")
	{
		userRoutes.POST("/", uc.Create)
		userRoutes.GET("/", uc.GetAll)
		userRoutes.GET("/:id", uc.GetByID)
		userRoutes.PUT("/:id", uc.Update)
		userRoutes.DELETE("/:id", uc.Delete)
	}
}

// SetupHealthRoutes настройка маршрутов для проверки состояния
func SetupHealthRoutes(r *gin.Engine, hc *HealthController) {
	r.GET("/health", hc.HealthCheck)
}

// SetupMetricsRoutes настройка маршрутов для метрик
func SetupMetricsRoutes(r *gin.Engine, mc *MetricsController) {
	r.GET("/metrics", mc.GetMetrics)
}

var (
	db *gorm.DB
)

func init() {
	var err error
	db, err = gorm.Open(sqlite.Open("users.db"), &gorm.Config{})
	if err != nil {
		panic("Failed to connect to database: " + err.Error())
	}

	// Migrate the schema
	db.AutoMigrate(&User{})
}

func main() {
	r := gin.Default()

	// Initialize controllers with database
	userController := NewUserController(db)
	healthController := NewHealthController()
	metricsController := NewMetricsController()

	// Setup routes
	SetupUserRoutes(r, userController)
	SetupHealthRoutes(r, healthController)
	SetupMetricsRoutes(r, metricsController)

	// Initialize metrics utils
	InitMetrics()

	r.Run(":8080")
}