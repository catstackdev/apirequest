package main

import (
	"net/http"

	"github.com/catstackdev/apirequest"
	responseadapter "github.com/catstackdev/apirequest/integration/apiresponse"
	"github.com/catstackdev/apiresponse"
)

func main() {
	_ = http.ListenAndServe(":8080", apiresponse.Recover(newHandler()))
}

func newHandler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /users", func(w http.ResponseWriter, r *http.Request) {
		page, err := apirequest.ParseQuery(r.URL.Query()).Int("page", 1)
		if err != nil {
			if mapped := responseadapter.Adapt(err); mapped != nil {
				err = mapped
			}
			_ = apiresponse.WriteError(w, r, err)
			return
		}
		_ = apiresponse.Write(w, http.StatusOK, apiresponse.OK(map[string]int{"page": page}))
	})
	return mux
}
