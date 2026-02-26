import grpc
import traffic_pb2
import traffic_pb2_grpc
import time

def run():
    # 连接 Go gRPC 服务
    channel = grpc.insecure_channel('localhost:50051')
    stub = traffic_pb2_grpc.TrafficServiceStub(channel)

    # 多个请求测试
    requests = [
        {"appName": "nginx", "targetReplicas": 7,"action":"扩容"},
    ]

    for req_data in requests:
        req = traffic_pb2.ScaleRequest(
            appName=req_data["appName"],
            targetReplicas=req_data["targetReplicas"],
            action = req_data["action"]
        )
        resp = stub.HandleRequests(req)
        print(f"Python 发送 {req_data['appName']} -> Go 返回: {resp.msg}")
        time.sleep(0.5)  # 可以模拟间隔发送

if __name__ == "__main__":
    run()