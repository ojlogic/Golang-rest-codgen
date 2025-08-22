package main

import (
    "github.com/labstack/echo/v4"
    "ex00/api"
)

func main() {
    e := echo.New() 
    server := &api.Server{}
    api.RegisterHandlers(e, server)
    e.Logger.Fatal(e.Start(":3333"))
}