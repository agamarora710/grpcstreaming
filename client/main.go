package main

import (
	"context"
	"io"
	"log"
	"time"

	pb "client/proto/gen"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/encoding/gzip"
	"google.golang.org/grpc/metadata"
)

func main() {
	conn, err := grpc.NewClient("localhost:50051", grpc.WithTransportCredentials(insecure.NewCredentials()),grpc.WithDefaultCallOptions(grpc.UseCompressor(gzip.Name))
	if err != nil {
		log.Fatalln(err)
	}
	defer conn.Close()

	ctx := context.Background()

	calcClient := pb.NewCalculatorClient(conn)

	req := &pb.FibonacciRequest{
		N: 10,
	}
	md := metadata.Pairs("authorization","Bearer jkvwbvwebvhjy")
	ctx = metadata.NewOutgoingContext(ctx,md)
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

	//---------------------------------------------------------------------

	stream2, err := calcClient.Transmit(ctx)

	if err != nil {
		log.Fatalln(err)
	}

	go func() {
		for {
			msg, err := stream2.Recv()
			if err == io.EOF {
				return
			}
			if err != nil {
				log.Fatalln(err)
			}
			log.Println("Server : ", msg.GetMessage())

		}
	}()
	messages := []string{
		"Hi",
		"How are you?",
		"Bye",
	}
	for _, m := range messages {
		err = stream2.Send(&pb.ChatMessage{
			Message: m,
		})
		if err != nil {
			log.Fatalln(err)
		}
		time.Sleep(time.Second)
	}

	stream2.CloseSend()

}
