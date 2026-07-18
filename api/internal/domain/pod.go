package domain

type PodStatus string
const (
    StatusPending   PodStatus = "Pending"
    StatusRunning   PodStatus = "Running"
    StatusSucceeded PodStatus = "Succeeded"
    StatusFailed    PodStatus = "Failed"
    StatusUnknown   PodStatus = "Unknown"
)

type Pod struct {
    name      string
    namespace string
	image string
    status    PodStatus
}

func NewPod(name string, namespace string, image string)(Pod, error){
	if (name=="" ){
		return Pod{}, ErrInvalidPodName
	}
	if (namespace==""){
		return Pod{}, ErrInvalidPodNamespace
	}
	if (image=="" ){
		return Pod{}, ErrInvalidPodImage
	}

	return Pod{name: name, namespace: namespace, image:image,status: StatusPending}, nil
}


func (pod Pod) Name() string      { return pod.name }
func (pod Pod) Namespace() string { return pod.namespace }
func (pod Pod) Status() PodStatus { return pod.status }
func (pod Pod) Image() string { return pod.image }

func (pod Pod) WithStatus( status PodStatus ) Pod {
	pod.status = status
	return pod
}