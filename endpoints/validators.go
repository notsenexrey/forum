package endpoints

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func validateInt(ctx *gin.Context, id string, bz int) (int64, error) {
	if id, err := strconv.ParseInt(ctx.Param(id), 10, bz); err != nil {
		ctx.JSON(http.StatusBadRequest, map[string]string{
			"error": err.Error(),
		})
		return 0, err
	} else {
		return id, nil
	}
}

func zatichka(database *gorm.DB) func(ctx *gin.Context) {
	return func(ctx *gin.Context) {

	}
}
