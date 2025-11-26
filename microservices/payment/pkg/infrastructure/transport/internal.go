package transport

import (
	"context"

	"github.com/google/uuid"

	api "payment/api/server/paymentinternal"
	"payment/pkg/application"
)

func NewInternalAPI(appService application.PaymentService) api.PaymentInternalServiceServer {
	return &internalAPI{
		appService: appService,
	}
}

type internalAPI struct {
	appService application.PaymentService
}

func (i *internalAPI) Ping(_ context.Context, _ *api.PingRequest) (*api.PingResponse, error) {
	return &api.PingResponse{
		Message: "pong",
	}, nil
}

func (i *internalAPI) CreateWallet(ctx context.Context, req *api.CreateWalletRequest) (*api.CreateWalletResponse, error) {
	userID, err := uuid.Parse(req.UserId)
	if err != nil {
		return nil, err
	}
	
	walletID, err := i.appService.CreateWallet(ctx, userID, req.InitialBalance)
	if err != nil {
		return nil, err
	}

	return &api.CreateWalletResponse{
		WalletId: walletID.String(),
	}, nil
}

func (i *internalAPI) InitiatePayment(ctx context.Context, req *api.InitiatePaymentRequest) (*api.InitiatePaymentResponse, error) {
	orderID, err := uuid.Parse(req.OrderId)
	if err != nil {
		return nil, err
	}
	
	userID, err := uuid.Parse(req.UserId)
	if err != nil {
		return nil, err
	}
	
	paymentID, err := i.appService.InitiatePayment(ctx, orderID, userID, req.Amount)
	if err != nil {
		return nil, err
	}

	return &api.InitiatePaymentResponse{
		PaymentId: paymentID.String(),
	}, nil
}

func (i *internalAPI) ProcessPayment(ctx context.Context, req *api.ProcessPaymentRequest) (*api.ProcessPaymentResponse, error) {
	paymentID, err := uuid.Parse(req.PaymentId)
	if err != nil {
		return nil, err
	}
	
	err = i.appService.ProcessPayment(ctx, paymentID)
	if err != nil {
		return nil, err
	}

	return &api.ProcessPaymentResponse{}, nil
}