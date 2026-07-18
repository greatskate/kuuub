package domain

import "context"

type PodRepository interface {
	List(ctx context.Context) ([]Pod, error)
	Create(ctx context.Context, pod Pod) (Pod, error)
}