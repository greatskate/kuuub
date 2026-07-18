// adapters/kubernetes/pod_adapter.go — squelette, pas complet
package kubernetes

import (
	"context"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"

	"kuuub/api/internal/domain"
)

type podRepository struct {
	clientset *kubernetes.Clientset
}

func NewPodRepository(clientset *kubernetes.Clientset) domain.PodRepository {
	return &podRepository{clientset: clientset}
}

func (repository *podRepository) List(ctx context.Context) ([]domain.Pod, error) {
	kubePods, err := repository.clientset.CoreV1().Pods("").List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, err
	}

	pods := make([]domain.Pod, 0, len(kubePods.Items))
	for _, kubePod := range kubePods.Items {
		image := ""
		if len(kubePod.Spec.Containers) > 0 {
			image = kubePod.Spec.Containers[0].Image
		}

		pod, err := domain.NewPod(kubePod.Name, kubePod.Namespace, image)
		if err != nil {
			// un pod du cluster ne devrait jamais avoir un nom/namespace/image vide,
			// mais on ignore plutôt que de faire échouer tout le List
			continue
		}
		pods = append(pods, pod.WithStatus(mapPodStatus(kubePod.Status.Phase)))
	}

	return pods, nil
}

func mapPodStatus(phase corev1.PodPhase) domain.PodStatus {
	switch phase {
	case corev1.PodPending:
		return domain.StatusPending
	case corev1.PodRunning:
		return domain.StatusRunning
	case corev1.PodSucceeded:
		return domain.StatusSucceeded
	case corev1.PodFailed:
		return domain.StatusFailed
	default:
		return domain.StatusUnknown
	}
}

func (repository *podRepository) Create(ctx context.Context, pod domain.Pod) (domain.Pod, error) {
	kubePod := &corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{
			Name:      pod.Name(),
			Namespace: pod.Namespace(),
		},
		Spec: corev1.PodSpec{
			Containers: []corev1.Container{
				{Name: pod.Name(), Image: pod.Image()},
			},
		},
	}

	created, err := repository.clientset.CoreV1().Pods(pod.Namespace()).Create(ctx, kubePod, metav1.CreateOptions{})
	if err != nil {
		return domain.Pod{}, err
	}

	createdPod, err := domain.NewPod(created.Name, created.Namespace, pod.Image())
	if err != nil {
		return domain.Pod{}, err
	}

	return createdPod.WithStatus(mapPodStatus(created.Status.Phase)), nil
}
