package config

import (
	smartdeployv1 "github.com/Alpha408-swjtu/Smartdeploy/apis/smartdeploys/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

var (
	MasterIp       = "192.168.32.170"
	NameSpace      = "nginx"
	PrometheusPort = ":30090"
	K8SConfig      *rest.Config
	K8SClient      *kubernetes.Clientset
	CRDClient      client.Client
)

func init() {
	config, err := clientcmd.BuildConfigFromFlags("", "D:/01biye/TDFA/kubeconfig")
	if err != nil {
		panic(err)
	}
	K8SConfig = config

	clientset, err := kubernetes.NewForConfig(config)
	if err != nil {
		panic(err)
	}

	sh := runtime.NewScheme()
	if err := smartdeployv1.SchemeBuilder.AddToScheme(sh); err != nil {
		panic(err)
	}

	crdClient, err := client.New(config, client.Options{
		Scheme: sh,
	})
	if err != nil {
		panic(err)
	}

	CRDClient = crdClient

	K8SClient = clientset
}
