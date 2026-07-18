package application

import (
	"context"
	"kuuub/api/internal/domain"
)

type PodService struct {
	repository domain.PodRepository
}

func NewPodService( repository domain.PodRepository) *PodService {
	return &PodService{repository:repository}
}

func (service *PodService) ListPods(ctx context.Context) ([]domain.Pod, error) {
	return service.repository.List(ctx)
}

func (service *PodService) CreatePod(ctx context.Context, name string, namespace string, image string) (domain.Pod, error) {
	pod, err := domain.NewPod(name, namespace, image)
	if err != nil {
		return domain.Pod{}, err
	}
	return service.repository.Create(ctx, pod)
}