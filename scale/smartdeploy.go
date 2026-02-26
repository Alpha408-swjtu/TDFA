package scale

import (
	"TDFA/config"
	"context"
	"fmt"

	smartdeployv1 "github.com/Alpha408-swjtu/Smartdeploy/apis/smartdeploys/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

// GetSmartdeploy 获取指定 namespace 和 name 的 Smartdeploy 实例
func GetSmartdeploy(namespace, name string) (*smartdeployv1.Smartdeploy, error) {
	sd := &smartdeployv1.Smartdeploy{}

	if err := config.CRDClient.Get(context.Background(), client.ObjectKey{
		Namespace: namespace,
		Name:      name,
	}, sd); err != nil {
		return nil, fmt.Errorf("获取 Smartdeploy %s/%s 失败: %v", namespace, name, err)
	}

	return sd, nil
}

// UpdateSmartdeployReplicas 修改 Smartdeploy 的副本数并更新
func UpdateSmartdeployReplicas(sd *smartdeployv1.Smartdeploy, replicas int32) error {
	if sd == nil {
		return fmt.Errorf("Smartdeploy 对象为空")
	}

	// 设置副本数
	sd.Spec.Replicas = replicas

	// 更新对象
	if err := config.CRDClient.Update(context.Background(), sd); err != nil {
		return fmt.Errorf("更新 Smartdeploy %s/%s 副本数失败: %v",
			sd.Namespace, sd.Name, err)
	}

	return nil
}
