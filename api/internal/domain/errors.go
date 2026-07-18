package domain

import "errors"

var ErrInvalidPodName = errors.New("pod name is not valid")

var ErrInvalidPodNamespace = errors.New("pod namespace is not valid")

var ErrInvalidPodImage = errors.New("pod image is not valid")