package handler

import (
	"fmt"
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/mstcl/labrat/config"
	"github.com/mstcl/labrat/internal/immich"
)

func Immich(c echo.Context) error {
	conn := immich.ImmichConnection{
		Host:   config.ImmichHost,
		ApiKey: config.ImmichApiKey,
	}
	res, err := conn.SendStatisticsRequest()
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, fmt.Sprintf("immich request: %v", err))
	}

	return c.JSON(http.StatusOK, res)
}
