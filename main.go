package main

import (
	laravel "go.laravel.com"

	"autobudget/bootstrap"
)

func main() {
	bootstrap.HostedAppKey()
	laravel.Run(bootstrap.Options())
}
