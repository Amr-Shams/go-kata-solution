package profile

import "context"

type Profile struct {
	Id   string `json:"id"`
	Name string `json:"name"`
}

type Service interface {
	Get(ctx context.Context, Id string) (*Profile, error)
}
