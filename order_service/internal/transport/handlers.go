package transport

import (
	"context"
	"database/sql"
	"net/http"
	"testask/pkg/logger"
)

func GetOrderHandler(w http.ResponseWriter, r *http.Request, srv ServiceInterface, ctx context.Context) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Content-Type", "application/json")

	lg := logger.LoggerFromCtx(ctx).Lg

	uid := r.URL.Query().Get("order_uid")
	ord, err := srv.GetOrder(uid)
	if err != nil {
		lg.Error(err.Error())
		w.WriteHeader(400)
		if err == sql.ErrNoRows {
			w.Write([]byte("this order doesn't exist"))
		} else {
			w.Write([]byte(err.Error()))
		}
		return
	}
	w.Write(ord)
}
