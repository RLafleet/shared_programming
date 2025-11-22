package transport

import (
	"context"
	"payment/pkg/domain/model"
	"payment/pkg/domain/service"
	pb "payment/pkg/infrastructure/transport/paymentinternal"
	"time"
)

// PaymentServer implements the gRPC service
type PaymentServer struct {
	pb.UnimplementedPaymentInternalServiceServer
	paymentService *service.PaymentService
}

// NewPaymentServer creates a new payment server
func NewPaymentServer(paymentService *service.PaymentService) *PaymentServer {
	return &PaymentServer{
		paymentService: paymentService,
	}
}

// Ping checks if the service is alive
func (s *PaymentServer) Ping(ctx context.Context, req *pb.PingRequest) (*pb.PingResponse, error) {
	return &pb.PingResponse{
		Message: "Payment service is alive",
	}, nil
}

// CreatePayment creates a new payment
func (s *PaymentServer) CreatePayment(ctx context.Context, req *pb.CreatePaymentRequest) (*pb.CreatePaymentResponse, error) {
	payment, err := s.paymentService.CreatePayment(req.OrderId, req.Amount, req.Currency, req.Method)
	if err != nil {
		return nil, err
	}

	return &pb.CreatePaymentResponse{
		PaymentId: payment.ID,
		OrderId:   payment.OrderID,
		Amount:    payment.Amount,
		Currency:  payment.Currency,
		Status:    string(payment.Status),
	}, nil
}

// GetPayment retrieves a payment by its ID
func (s *PaymentServer) GetPayment(ctx context.Context, req *pb.GetPaymentRequest) (*pb.GetPaymentResponse, error) {
	payment, err := s.paymentService.GetPayment(req.PaymentId)
	if err != nil {
		return nil, err
	}

	return &pb.GetPaymentResponse{
		PaymentId: payment.ID,
		OrderId:   payment.OrderID,
		Amount:    payment.Amount,
		Currency:  payment.Currency,
		Status:    string(payment.Status),
		Method:    string(payment.Method),
		CreatedAt: payment.CreatedAt.Format(time.RFC3339),
		UpdatedAt: payment.UpdatedAt.Format(time.RFC3339),
	}, nil
}

// UpdatePaymentStatus updates the status of a payment
func (s *PaymentServer) UpdatePaymentStatus(ctx context.Context, req *pb.UpdatePaymentStatusRequest) (*pb.UpdatePaymentStatusResponse, error) {
	err := s.paymentService.UpdatePaymentStatus(req.PaymentId, model.PaymentStatus(req.Status))
	if err != nil {
		return nil, err
	}

	return &pb.UpdatePaymentStatusResponse{
		Success: true,
	}, nil
}

// ListPayments retrieves a list of payments
func (s *PaymentServer) ListPayments(ctx context.Context, req *pb.ListPaymentsRequest) (*pb.ListPaymentsResponse, error) {
	limit := int(req.Limit)
	if limit <= 0 {
		limit = 10
	}
	
	offset := int(req.Page-1) * limit
	if offset < 0 {
		offset = 0
	}

	payments, err := s.paymentService.ListPayments(limit, offset)
	if err != nil {
		return nil, err
	}

	var pbPayments []*pb.Payment
	for _, payment := range payments {
		pbPayments = append(pbPayments, &pb.Payment{
			PaymentId: payment.ID,
			OrderId:   payment.OrderID,
			Amount:    payment.Amount,
			Currency:  payment.Currency,
			Status:    string(payment.Status),
			Method:    string(payment.Method),
			CreatedAt: payment.CreatedAt.Format(time.RFC3339),
			UpdatedAt: payment.UpdatedAt.Format(time.RFC3339),
		})
	}

	return &pb.ListPaymentsResponse{
		Payments: pbPayments,
		Total:    int32(len(payments)),
		Page:     req.Page,
		Limit:    req.Limit,
	}, nil
}