package scale

import (
	"TDFA/config"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

type PromData struct {
	Status string `json:"status"`
	Data   struct {
		ResultType string `json:"resultType"`
		Result     []struct {
			Metric map[string]string `json:"metric"`
			Value  []interface{}     `json:"value"`
		} `json:"result"`
	} `json:"data"`
}

// 查询pod网络指标
func GetPodNetworkInfo(podName, namespace string, networkstatus int) float64 {
	// 构造查询参数
	var target string
	query := url.Values{}

	switch networkstatus {
	case 0:
		//获取pod平均QPS
		target = "QPS"
		query.Add("query", fmt.Sprintf(
			`sum(rate(istio_requests_total{namespace="%s", pod="%s"}[30s])) by (namespace, pod)`,
			namespace,
			podName,
		))
	case 1:
		//获取Pod入口带宽
		target = "入口带宽"
		query.Add("query", fmt.Sprintf(
			`sum(rate(container_network_receive_bytes_total{namespace="%s", pod="%s"}[30m])) by (pod) / 1024`,
			namespace,
			podName,
		))
	case 2:
		//获取Pod出口带宽
		target = "出口带宽"
		query.Add("query", fmt.Sprintf(
			`sum(rate(container_network_transmit_bytes_total{namespace="%s", pod="%s"}[30m])) by (pod) / 1024`,
			namespace,
			podName,
		))
	default:
		log.Panic("参数非法")
	}

	// 构造完整 URL
	baseURL := "http://" + config.MasterIp + config.PrometheusPort + "/api/v1/query"
	fullURL := baseURL + "?" + query.Encode()

	// 最多发送三次请求
	for attempt := 0; attempt < 3; attempt++ {

		resp, err := http.Get(fullURL)
		if err != nil {

			log.Printf("[ERROR] Request error for pod %s (attempt %d): %v\n", podName, attempt+1, err)
			time.Sleep(2 * time.Second)
			continue
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			log.Printf("[ERROR] Unexpected status code for pod %s (attempt %d): %d\n", podName, attempt+1, resp.StatusCode)
			body, _ := ioutil.ReadAll(resp.Body)
			fmt.Println(string(body))
			time.Sleep(2 * time.Second)
			continue
		}

		body, err := ioutil.ReadAll(resp.Body)
		if err != nil {
			log.Printf("[ERROR] Failed to read response body for pod %s (attempt %d): %v\n", podName, attempt+1, err)
			time.Sleep(2 * time.Second)
			continue
		}

		var promData PromData
		if err := json.Unmarshal(body, &promData); err != nil {
			log.Printf("[ERROR] Failed to parse JSON response for pod %s (attempt %d): %v\n", podName, attempt+1, err)
			time.Sleep(2 * time.Second)
			continue
		}

		if len(promData.Data.Result) == 0 {
			log.Printf("[ERROR] No QPS data found for pod %s in namespace %s.\n", podName, namespace)
			return 0
		}

		// 取第一个结果（sum 后理论只有一个）
		result := promData.Data.Result[0]

		if len(result.Value) == 2 {
			if qpsStr, ok := result.Value[1].(string); ok {
				qps, _ := strconv.ParseFloat(qpsStr, 64)
				log.Printf("[DEBUG] %s当前的%s为:%.4f\n", podName, target, qps)
				return qps
			}
		}

		log.Printf("[ERROR] No valid QPS data for pod %s.\n", podName)
		return 0
	}

	log.Printf("[ERROR] Failed to fetch QPS for pod %s after 3 attempts.\n", podName)
	return 0
}
