package kubernetes

import (
	"fmt"
	"strings"

	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/tools/clientcmd"
)

func NewClientset() (*kubernetes.Clientset, error) {
	// respecte KUBECONFIG (comme kubectl) avant de retomber sur ~/.kube/config
	loadingRules := clientcmd.NewDefaultClientConfigLoadingRules()

	config, err := clientcmd.BuildConfigFromFlags("", loadingRules.GetDefaultFilename())
	if err != nil {
		return nil, fmt.Errorf("loading kubeconfig: %w", err)
	}

	// le kubeconfig pointe vers 127.0.0.1 (valide sur l'hôte), mais depuis le
	// container Docker Compose le cluster kind n'est joignable qu'via host.docker.internal
	config.Host = strings.Replace(config.Host, "127.0.0.1", "host.docker.internal", 1)

	// le certificat du cluster n'est valide que pour "localhost" (pas host.docker.internal) :
	// on garde la vérification TLS active en forçant le nom vérifié à "localhost"
	config.TLSClientConfig.ServerName = "localhost"

	clientset, err := kubernetes.NewForConfig(config)
	if err != nil {
		return nil, fmt.Errorf("building clientset: %w", err)
	}

	return clientset, nil
}
