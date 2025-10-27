package main

import (
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

func main() {
	e := echo.New()

	// ROOT LEVEL LOGGER
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())

	e.GET("/", func(c echo.Context) error {

		return c.String(http.StatusOK, "Hello, World!")
	})

	e.POST("/users", saveUser)
	e.GET("/search", search)
	e.Logger.Fatal(e.Start(":1323"))
}

type User struct {
	Name  string `form:"name" json:"name" query:"name"`
	Email string `form:"email" json:"email" query:"email"`
	Phone string `form:"phone" json:"phone" query:"phone"`
}

func saveUser(c echo.Context) error {
	//var user User
	//if err := c.Bind(&user); err != nil {
	//	return c.JSON(http.StatusBadRequest, map[string]interface{}{})
	//}
	//
	//return c.JSON(http.StatusOK, user)

	var user User
	// Manually use DefaultBinder to bind the request body
	err := (&echo.DefaultBinder{}).BindBody(c, &user)
	//err := (&echo.DefaultBinder{}).BindQueryParams(c, &user)
	//err := (&echo.DefaultBinder{}).BindPathParams(c, &user)
	//err := (&echo.DefaultBinder{}).BindHeaders(c, &user)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"error":   true,
			"message": "Invalid request body",
			"details": err.Error(),
		})
	}

	// Example: do something with the user data
	return c.JSON(http.StatusOK, map[string]interface{}{
		"success": true,
		"user":    user,
	})
}

func search(c echo.Context) error {
	var opts struct {
		IDs    []int64
		Active bool
	}
	length := int64(50)

	err := echo.QueryParamsBinder(c).
		Int64("length", &length).
		// MustInt64("length", &length).
		Int64s("id", &opts.IDs).
		Bool("active", &opts.Active).
		BindError()

	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"error":   true,
			"message": "Invalid request body",
			"details": err.Error(),
		})
	}

	// Example: do something with the user data
	return c.JSON(http.StatusOK, map[string]interface{}{
		"success": true,
		"length":  length,
		"opts":    opts,
	})
}
