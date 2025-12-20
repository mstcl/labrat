package handler

import (
	"fmt"
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/mstcl/labrat/config"
	"github.com/mstcl/labrat/internal/beszel"
)

func Beszel(c echo.Context) error {
	conn := beszel.BeszelConnection{
		Host:  config.BeszelHost,
		Token: beszel.BeszelToken,
	}
	res, err := conn.GetSystems()
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, fmt.Sprintf("beszel request: %v", err))
	}

	return c.JSON(http.StatusOK, res)
}
