package welcome

import (
	"app/jobs"

	"go.laravel.com/queue"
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

	if _, err := queue.Dispatch(r, jobs.GreetingWorld{Message: "World"}); err != nil {
		return web.Fail(err)
	}

	return web.JSON(value)
}
