package routers

import (
	"fmt"
	"net/http"
)

func Match(r *http.Request) {
	fmt.Println(r)
}
