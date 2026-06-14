package health

import (
	"fmt"
	"net/http"
)

func Start(port int) {

	mux := http.NewServeMux()

	mux.HandleFunc("/healthz", func(
		w http.ResponseWriter,
		r *http.Request,
	) {
		w.WriteHeader(http.StatusOK)
		_, _ = fmt.Fprint(w, "ok")
	})

	go http.ListenAndServe(
		fmt.Sprintf(":%d", port),
		mux,
	)
}
