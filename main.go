package main

import (
	laravel "go.laravel.com"

	"github.com/prijesh1/LaravelGoDemo/bootstrap"
)

func main() {
	laravel.Run(bootstrap.Options())
}
