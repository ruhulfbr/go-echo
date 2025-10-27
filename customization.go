package main

import (
	"net"
	"net/http"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"github.com/labstack/gommon/log"
)

type UserInfo struct {
	Name     string
	Username string
	Email    string
	Phone    int
}

func main() {
	e := echo.New()

	e.HideBanner = true
	e.HidePort = false
	e.Server.ReadTimeout = 60 * time.Second

	if l, ok := e.Logger.(*log.Logger); ok {
		l.SetHeader("${time_rfc3339} ${level}")
	}

	// ROOT LEVEL LOGGER
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())

	group := e.Group("/api")

	group.GET("/custom", func(c echo.Context) error {
		user := &UserInfo{
			Name:     "Ruhul",
			Username: "ruhul",
			Email:    "ruhul11bd@gmail.com",
			Phone:    13264826486,
		}

		return c.JSON(http.StatusOK, user)
	})

	l, err := net.Listen("tcp", ":1323")
	if err != nil {
		e.Logger.Fatal(err)
	}

	e.Listener = l

	e.Logger.Fatal(e.Start(""))
}
