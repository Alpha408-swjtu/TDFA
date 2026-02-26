package scale

import (
	"TDFA/config"
	"context"
	"log"
	"math"
	"sort"
	"time"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

var (
	maxQPS       float64
	maxIngressGW float64
	maxEgressGW  float64
)

type podScore struct {
	Pod   corev1.Pod
	Score float64
}

func ScaleUp(appName string, targetReplicas int32) {
	sd, err := GetSmartdeploy(config.NameSpace, appName)
	if err != nil {
		log.Fatal(err)
	}

	if targetReplicas <= sd.Spec.Replicas {
		log.Fatal("错误，目标副本数与当前副本数不匹配")
	}

	if err = UpdateSmartdeployReplicas(sd, targetReplicas); err != nil {
		log.Fatal(err)
	}

}

func ScaleDown(appName string, targetReplicas int32) {
	sd, err := GetSmartdeploy(config.NameSpace, appName)
	if err != nil {
		log.Fatal(err)
	}

	currentReplicas := sd.Spec.Replicas
	log.Printf("[DEBUG] %s当前副本数是:%d", appName, currentReplicas)
	if targetReplicas >= currentReplicas {
		log.Fatal("错误，目标副本数与当前副本数不匹配")
	}

	//缩容算法
	targetPods, err := PodsToBeDeleted(appName, currentReplicas, targetReplicas)
	if err != nil {
		log.Fatal(err)
	}

	//配置探针 让pod不ready
	for _, pod := range targetPods {
		if err := SetPodNotReady(pod.Name, pod.Namespace); err != nil {
			log.Fatal(err)
		}
	}

	time.Sleep(5 * time.Second)

	//加注解，smartdeploy删除Pod
	for i := range targetPods {
		if err := AddDeleteAnnotationAndUpdate(&targetPods[i]); err != nil {
			log.Printf("[ERROR] failed to mark pod %s for deletion: %v",
				targetPods[i].Name, err)
		} else {
			log.Printf("[INFO] pod %s被标记删除", targetPods[i].Name)
		}
	}
}

// 选中待删除的目标Pod
func PodsToBeDeleted(appName string, currentReplicas int32, targetReplicas int32) ([]corev1.Pod, error) {
	//选Smartdeploy所有的关联Pod,过滤掉正在Terminating的Pod
	labelSelector := "app=" + appName

	podList, err := config.K8SClient.CoreV1().Pods(config.NameSpace).List(context.TODO(), metav1.ListOptions{
		LabelSelector: labelSelector,
	})
	if err != nil {
		return nil, err
	}

	var activePods []corev1.Pod
	for _, pod := range podList.Items {
		if pod.DeletionTimestamp == nil {
			activePods = append(activePods, pod)
		}
	}

	var scoredPods []podScore

	for _, pod := range activePods {
		qps := GetPodNetworkInfo(pod.Name, pod.Namespace, 0)
		ingressBW := GetPodNetworkInfo(pod.Name, pod.Namespace, 1)
		egressBW := GetPodNetworkInfo(pod.Name, pod.Namespace, 2)

		if qps > maxQPS {
			maxQPS = qps
		}

		if ingressBW > maxIngressGW {
			maxIngressGW = ingressBW
		}

		if egressBW > maxEgressGW {
			maxEgressGW = egressBW
		}

		score := ScorePodPerformance(qps, ingressBW, egressBW, maxQPS, maxIngressGW, maxEgressGW)
		scoredPods = append(scoredPods, podScore{
			Pod:   pod,
			Score: score,
		})
	}

	deleteNum := currentReplicas - targetReplicas

	log.Printf("[INFO] 需要删除%d个Pod", deleteNum)

	podsNeedToDelete := SelectLowestScorePods(scoredPods, int(deleteNum))

	return podsNeedToDelete, nil
}

func ScorePodPerformance(qps, ingressBW, egressBW, qpsMax, ingressMax, egressMax float64) float64 {

	// 避免除零
	if qpsMax == 0 {
		qpsMax = 1
	}
	if ingressMax == 0 {
		ingressMax = 1
	}
	if egressMax == 0 {
		egressMax = 1
	}

	// 归一化
	qpsNorm := qps / qpsMax
	ingressNorm := ingressBW / ingressMax
	egressNorm := egressBW / egressMax

	// 非线性映射,避免某个指标异常大 拉高整体评分
	qpsNorm = math.Log(1+qps) / math.Log(1+qpsMax)

	// 加权组合
	score := 0.5*qpsNorm + 0.25*ingressNorm + 0.25*egressNorm

	return score
}

// 从Pod评分列表中选出需要删除的Pod TOP-N排序选择算法
func SelectLowestScorePods(pods []podScore, count int) []corev1.Pod {
	if count <= 0 || len(pods) == 0 {
		return nil
	}
	if count >= len(pods) {
		// 如果删除数量超过现有Pod数量，直接返回所有
		result := make([]corev1.Pod, len(pods))
		for i, ps := range pods {
			result[i] = ps.Pod
		}
		return result
	}

	// 按评分升序排序，评分最低的在前
	sort.Slice(pods, func(i, j int) bool {
		return pods[i].Score < pods[j].Score
	})

	// 取前count个Pod
	result := make([]corev1.Pod, count)
	for i := 0; i < count; i++ {
		result[i] = pods[i].Pod
		name := pods[i].Pod.Name
		log.Printf("[DEBUG] 需要删除的Pod是:%s", name)
	}

	return result
}
