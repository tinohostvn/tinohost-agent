package v2

import (
	"github.com/tinohost/tinohost-agent/app/api/v2/helper"
	"github.com/gin-gonic/gin"
)

func (b *BaseApi) CheckHealth(c *gin.Context) {
	helper.Success(c)
}
