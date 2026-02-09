package main

import (
	"iploc/iploc/storage"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/vanderw/goskel/log"
	"github.com/vanderw/goskel/utils"
	"go.uber.org/zap"
)

func onRoot(c *gin.Context) {
	c.String(http.StatusOK, "TBD")
}

func onIp(c *gin.Context) {
	ip := c.Param("ip")
	if !utils.ValidIp(ip) {
		c.AbortWithStatus(http.StatusBadRequest)
		log.Error("invalid ip", zap.String("ip", ip))
		return
	}
	telp.Info("received request", ip)
	geo, err := storage.DefIpStore.Get(ip)
	if err != nil {
		c.AbortWithStatus(http.StatusInternalServerError)
		log.Error("failed to get geo of ip", zap.String("ip", ip), zap.Error(err))
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"ip":           ip,
		"country_code": geo,
	})
}

func onReload(c *gin.Context) {
	c.String(http.StatusNotFound, "not found")
}
