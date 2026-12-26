package config

import (
	"log"

	"github.com/gin-gonic/gin"
)

func SetTrustedProxies(router *gin.Engine, trustedProxies []string) {
	if err := router.SetTrustedProxies(trustedProxies); err != nil {
		log.Fatalf("Failed to configure trusted proxies: %v", err)
	}
}
