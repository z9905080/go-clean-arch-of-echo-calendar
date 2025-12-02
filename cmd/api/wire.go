//go:build wireinject
// +build wireinject

package main

import (
	"github.com/google/wire"
	"github.com/labstack/echo/v4"
)

// initializeServer initializes the entire application using Wire
func initializeServer() (*echo.Echo, error) {
	wire.Build(AllProviderSets)
	return nil, nil
}
