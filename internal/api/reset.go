package api

import (
	"log"
	"net/http"
)

func (cfg *ApiConfig) HandlerReset(w http.ResponseWriter, r *http.Request) {
	if cfg.Platform != "dev" {
		resError(w, http.StatusForbidden, "Reset is only allowed in dev environment.", nil)
		return
	}

	cfg.FileserverHits.Store(0)
	if err := cfg.Db.DeleteUsers(r.Context()); err != nil {
		log.Print("error deleting users")
		resError(w, http.StatusInternalServerError, "Something went wrong", err)
		return
	}

	resJSON(w, http.StatusOK, struct{ Res string }{Res: "Hits reset to 0 and database reset to initial state."})
}
