package scale

import (
	"TDFA/config"
	"context"
	"os"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes/scheme"
	"k8s.io/client-go/tools/remotecommand"
	"k8s.io/client-go/util/retry"
)

func SetPodNotReady(podName, namespace string) error {
	cmd := []string{"sh", "-c", "rm -f /tmp/ready"}
	containerName := "readiness-sidecar"

	req := config.K8SClient.CoreV1().RESTClient().
		Post().
		Resource("pods").
		Name(podName).
		Namespace(namespace).
		SubResource("exec").VersionedParams(&corev1.PodExecOptions{
		Command:   cmd,
		Container: containerName,
		Stdin:     false,
		Stdout:    true,
		Stderr:    true,
		TTY:       false,
	}, scheme.ParameterCodec)

	executor, err := remotecommand.NewSPDYExecutor(config.K8SConfig, "POST", req.URL())
	if err != nil {
		return err
	}

	err = executor.Stream(remotecommand.StreamOptions{
		Stdout: os.Stdout,
		Stderr: os.Stderr,
	})
	if err != nil {
		return err
	}

	return nil
}

func AddDeleteAnnotationAndUpdate(pod *corev1.Pod) error {

	return retry.RetryOnConflict(retry.DefaultRetry, func() error {

		latestPod, err := config.K8SClient.CoreV1().
			Pods(pod.Namespace).
			Get(context.TODO(), pod.Name, metav1.GetOptions{})
		if err != nil {
			return err
		}

		if latestPod.Annotations == nil {
			latestPod.Annotations = make(map[string]string)
		}

		latestPod.Annotations["smartdeploy/delete"] = "true"

		_, err = config.K8SClient.CoreV1().
			Pods(latestPod.Namespace).
			Update(context.TODO(), latestPod, metav1.UpdateOptions{})

		return err
	})
}
