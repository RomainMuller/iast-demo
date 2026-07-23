package main

import (
	"fmt"
	"net/http"
	"strings"

	"crypto"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func main() {
	// 1. Initialize the Chi router
	r := chi.NewRouter()

	// 2. Add Middleware (optional but recommended)
	r.Use(middleware.Logger)

	// 3. Create a Dummy API (GET Endpoint)
	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		algName := r.URL.Query().Get("alg")

		var h crypto.Hash
		for alg := range 19 {
			c := crypto.Hash(alg)
			if !c.Available() {
				continue
			}
			if strings.EqualFold(c.String(), algName) {
				h = c
				break
			}
		}
		if h == 0 {
			w.WriteHeader(http.StatusBadRequest)
			w.Write(fmt.Appendf([]byte(nil), "Missing or invalid alg parameter %#v", algName))
			return
		}

		digest := h.New()
		digest.Write([]byte(r.URL.Query().Get("msg")))
		res := digest.Sum(nil)
		w.WriteHeader(http.StatusOK)
		fmt.Fprintf(w, "%x\n", res)
	})

	// 4. Run the Server on Port 3000
	http.ListenAndServe(":3000", r)
}
