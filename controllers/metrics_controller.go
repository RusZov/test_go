package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"userservice/utils"
)

type MetricsController struct{}

func NewMetricsController() *MetricsController {
	return &MetricsController{}
}

func (mc *MetricsController) GetMetrics(c *gin.Context) {
	metrics := utils.GetMetrics()
	c.JSON(http.StatusOK, metrics)
}