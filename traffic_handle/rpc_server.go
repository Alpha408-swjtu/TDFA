package traffic_handle

import (
	"TDFA/scale"
	"context"
	"log"
	"net"

	"google.golang.org/grpc"
)

type TrafficServer struct {
	UnimplementedTrafficServiceServer
}

// 处理模型发送来的扩缩容决策
func (s *TrafficServer) HandleRequests(ctx context.Context, req *ScaleRequest) (*Ack, error) {
	log.Println("[INFO] RPC RECIVED")

	// 校验 Action
	switch req.Action {
	case "扩容":
		//和k8s交互走扩容
		log.Printf("[info] 将%s扩容至目标副本数%d", req.AppName, req.TargetReplicas)
		scale.ScaleUp(req.AppName, req.TargetReplicas)
		log.Println("[INFO] 扩容完毕------------------------------------------------")
	case "缩容":
		//和k8s交互走缩容
		log.Printf("[INFO] 将%s缩容至目标副本数%d", req.AppName, req.TargetReplicas)
		scale.ScaleDown(req.AppName, req.TargetReplicas)
		log.Println("[INFO] 缩容完毕-----------------------------------------------")
	case "不变":
	default:
		return &Ack{Msg: "失败: action非法"}, nil
	}

	return &Ack{Msg: "ok"}, nil
}

func StartGrpcServer() error {
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		return err
	}
	grpcServer := grpc.NewServer()
	RegisterTrafficServiceServer(grpcServer, &TrafficServer{})
	log.Println("gRPC server listening on :50051")
	return grpcServer.Serve(lis)
}
