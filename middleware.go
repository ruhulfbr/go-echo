package main

import (
	"net/http"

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
	e.HidePort = true

	if l, ok := e.Logger.(*log.Logger); ok {
		l.SetHeader("${time_rfc3339} ${level}")
	}

	// ROOT LEVEL LOGGER
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())

	group := e.Group("/api")
	group.Use(middleware.BasicAuth(func(username, password string, c echo.Context) (bool, error) {
		return username == "ruhul" && password == "password", nil
	}))

	// Route level middleware
	track := func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			println("Request to /users")
			return next(c)
		}
	}

	track2 := func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			println("Thiis is from track 2 middleware to /users")
			return next(c)
		}
	}

	group.GET("/users", func(c echo.Context) error {
		user := &UserInfo{
			Name:     "Ruhul",
			Username: "ruhul",
			Email:    "ruhul11bd@gmail.com",
			Phone:    13264826486,
		}

		return c.JSON(http.StatusOK, user)
	}, track, track2)

	e.Logger.Fatal(e.Start(":1323"))
}
