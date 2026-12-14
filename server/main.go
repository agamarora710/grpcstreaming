package main

import (
	"log"
	"net"
	genpb "server/proto/gen"
	pb "server/proto/gen"
	"time"

	"google.golang.org/grpc"
)

type server struct {
	pb.UnimplementedCalculatorServer
}

func (s *server) GenerateFibonacci(req *pb.FibonacciRequest, stream pb.Calculator_GenerateFibonacciServer) error {
	n := req.N
	a, b := 0, 1

	for i := 0; i < int(n); i++ {
		err := stream.Send(&pb.FibonacciResponse{
			Number: int32(a),
		})
		if err != nil {
			return err
		}
		a, b = b, a+b
		time.Sleep(time.Second)
	}
	return nil
}
func main() {
	addr := ":50051"
	lis, err := net.Listen("tcp", addr)

	if err != nil {
		log.Fatal(err)
	}
	grpcserver := grpc.NewServer()
	genpb.RegisterCalculatorServer(grpcserver, &server{})

	err = grpcserver.Serve(lis)
	if err != nil {
		log.Fatal(err)
	}

}
