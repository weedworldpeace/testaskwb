package repository

import (
	"context"
	"encoding/json"
	"testask/internal/models"
	"testask/pkg/data/cache"
	"testask/pkg/data/pg"
)

type Repository struct {
	db     *pg.DB
	cached *cache.Cache
}

func (r *Repository) GetOrder(uid string) ([]byte, error) {
	v, err := r.cached.Rd.Get(context.Background(), uid).Result()
	if err == nil {
		return []byte(v), nil
	}
	var ord models.Order
	if err := r.db.Db.Get(&ord, `select order_data from orders where order_uid = $1`, uid); err != nil {
		return nil, err
	}
	err = r.cached.Rd.Set(context.Background(), uid, []byte(ord.OrderData), 0).Err()
	if err != nil {
		return ord.OrderData, err
	}
	return ord.OrderData, nil
}

func (r *Repository) CreateOrder(data []byte) error {
	var ord models.Order

	err := json.Unmarshal(data, &ord)
	if err != nil {
		return err
	}

	if _, err = r.db.Db.Exec(`insert into orders (order_uid, order_data) values ($1, $2) on conflict (order_uid) do update set order_data = $2`, ord.OrderUid, data); err != nil {
		return err
	}

	err = r.cached.Rd.Set(context.Background(), ord.OrderUid, data, 0).Err()
	if err != nil {
		return err
	}
	return nil
}

func New(db *pg.DB, cached *cache.Cache) *Repository {
	return &Repository{db, cached}
}
