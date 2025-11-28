package grpc

import (
	"context"
	"myservice/internal/service"

	pb "myservice/pb"
)

type GRPCServer struct {
	pb.UnimplementedUserServiceServer
	svc service.UserService
}

func NewGRPCServer(svc service.UserService) *GRPCServer {
	return &GRPCServer{svc: svc}
}

func (s *GRPCServer) GetUser(ctx context.Context, req *pb.GetUserRequest) (*pb.GetUserResponse, error){
	u,err:=s.svc.GetUser(ctx, req.Id)
	if err!=nil{
		return nil, err
	}
	if u==nil{
		return &pb.GetUserResponse{User:nil}, nil 
	}
	return &pb.GetUserResponse{
		User: &pb.User{
			Id:u.ID,
			Name:u.Name,
			Email:u.Email,
		},
	}, nil 
} 

func (s *GRPCServer) CreateUser(ctx context.Context, req *pb.CreateUserRequest) (*pb.CreateUserResponse, error){
	u,err:=s.svc.CreateUser(ctx, req.Name, req.Email)
	if err!=nil {
		return nil, err
	}
	return &pb.CreateUserResponse{
		User: &pb.User{Id: u.ID, Name:u.Name, Email:u.Email},
	}, nil 
}