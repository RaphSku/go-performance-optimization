package main

import (
	"fmt"
	"net/url"
)

func main() {
	pattern := `[a-zA-Z]`

	q := url.Values{}
	q.Set("regex", pattern)

	u := url.URL{
		Scheme:   "http",
		Host:     "localhost:10200",
		Path:     "api/v1/filter/messages",
		RawQuery: q.Encode(),
	}

	fmt.Println(u.String())
}
