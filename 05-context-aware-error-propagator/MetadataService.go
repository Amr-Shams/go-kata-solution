package main

import "context"

type MetadataService struct {
	m map[string]string
}

func NewMetadataService() *MetadataService {
	return &MetadataService{map[string]string{}}
}

func (ms *MetadataService) GetMetadata() map[string]string {
	return ms.m
}

func (ms *MetadataService) Process(ctx context.Context, key string) (string, error) {
	select {
	case <-ctx.Done():
		// todo should return an error
		return "", MetadataError{Msg: "Metadata Failed", Err: ctx.Err()}
	default:
		return ms.m[key], nil
	}
}
