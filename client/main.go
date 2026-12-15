package main

import (
	"context"
	"io"
	"log"
	"time"

	pb "client/proto/gen"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	conn, err := grpc.NewClient("localhost:50051", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalln(err)
	}
	defer conn.Close()

	ctx := context.Background()

	calcClient := pb.NewCalculatorClient(conn)

	req := &pb.FibonacciRequest{
		N: 10,
	}
	stream, err := calcClient.GenerateFibonacci(ctx, req)

	if err != nil {
		log.Fatalln(err)
	}
	for {
		resp, err := stream.Recv()
		if err == io.EOF {
			log.Println("End of Stream")
			break
		}
		if err != nil {
			log.Fatalln(err)
		}
		log.Println("Fibonacci number: ", resp.GetNumber())
	}
	//-------------------------------------------

	stream1, err := calcClient.SendNumbers(ctx)
	if err != nil {
		log.Fatalln(err)
	}
	for num := range 9 {
		err = stream1.Send(&pb.NumberRequest{Number: int32(num)})
		if err != nil {
			log.Fatalln(err)
		}
		time.Sleep(time.Second)
	}
	res, err := stream1.CloseAndRecv()
	if err != nil {
		log.Fatalln(err)
	}
	log.Println("Response after stream", res.Sum)
}
