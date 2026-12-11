package welcome

import (
	"go.laravel.com/web"
)

type QueryStrings struct {
	Message string `json:"message"`
}

func Show(r *web.Request) *web.Response {

	value := make(map[string]any)
	qs := QueryStrings{}

	if err := r.QueryInto(&qs); err != nil {
		return web.Fail(err)
	}

	value["message"] = qs.Message
	value["success"] = true

	return web.JSON(value)
}
