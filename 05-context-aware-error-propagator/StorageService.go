package main

import "context"

type StorageService struct {
	m map[string]string
}

func NewStorageService() *StorageService {
	return &StorageService{map[string]string{}}
}

func (s *StorageService) Set(key string, value string) {
	s.m[key] = value
}

func (s *StorageService) Process(ctx context.Context, key string) (string, error) {
	select {
	case <-ctx.Done():
		// todo should return an error
		return "", StorageQuotaError{Msg: "Storage Failed", Err: ctx.Err(), ResetTime: 10}
	default:
		return s.m[key], nil
	}
}
