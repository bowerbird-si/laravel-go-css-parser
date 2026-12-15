package laravelcssparser_test

import (
	"fmt"

	cssparser "github.com/bowerbird-si/laravel-go-css-parser"
	"github.com/bowerbird-si/laravel-go-css-parser/laravelcssparser"
)

func ExampleNewService() {
	cfg := laravelcssparser.DefaultConfig()
	cfg.DefaultOutputFormat = cssparser.NewCompactOutputFormat()

	svc, err := laravelcssparser.NewService(cfg)
	if err != nil {
		panic(err)
	}
	doc, err := svc.Parse(".card { padding: 12px; color: rgb(255, 255, 255); }")
	if err != nil {
		panic(err)
	}
	out, err := svc.Render(doc)
	if err != nil {
		panic(err)
	}
	fmt.Println(out)
	// Output:
	// .card{padding:12px;color:#fff}
}
