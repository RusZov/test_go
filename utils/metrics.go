package utils

import (
	"sync"
	"time"
)

type Metrics struct {
	RequestCount   int       `json:"request_count"`
	ErrorCount     int       `json:"error_count"`
	LastRequest    time.Time `json:"last_request"`
	Uptime         string    `json:"uptime"`
	ServerStart    time.Time `json:"server_start"`
	mutex          sync.RWMutex
}

var metrics *Metrics

func InitMetrics() {
	metrics = &Metrics{
		ServerStart: time.Now(),
	}
	
	// Start a goroutine to update uptime
	go func() {
		ticker := time.NewTicker(1 * time.Second)
		defer ticker.Stop()
		
		for range ticker.C {
			// Update uptime string
		}
	}()
}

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

func IncrementRequestCount() {
	metrics.mutex.Lock()
	defer metrics.mutex.Unlock()
	
	metrics.RequestCount++
	metrics.LastRequest = time.Now()
}

func IncrementErrorCount() {
	metrics.mutex.Lock()
	defer metrics.mutex.Unlock()
	
	metrics.ErrorCount++
}