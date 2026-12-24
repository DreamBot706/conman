package main

import (
	"fmt"
	"os"

	"google.golang.org/grpc"
	conmanv1 "github.com/DreamBot706/conman/api/conman/v1"
)

type conmanServer struct {
	conmanv1.UnimplementedConmanServer
}

func main(){

}