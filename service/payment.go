package service

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"connectrpc.com/connect"
	payment "github.com/kevenmiano/rinha2025/gen"
	"github.com/kevenmiano/rinha2025/gen/paymentconnect"
	"github.com/kevenmiano/rinha2025/grain"
	"github.com/pkg/errors"
	goakt "github.com/tochemey/goakt/v3/actor"
	"github.com/tochemey/goakt/v3/log"
	"golang.org/x/net/http2"
	"golang.org/x/net/http2/h2c"
)

type PaymentService struct {
	actorSystem goakt.ActorSystem
	logger      log.Logger
	port        int
	server      *http.Server
}

func NewPaymentService(
	actorSystem goakt.ActorSystem,
	logger log.Logger,
	port int,
) *PaymentService {
	return &PaymentService{
		actorSystem: actorSystem,
		logger:      logger,
		port:        port,
	}
}

var _ paymentconnect.PaymentServiceHandler = &PaymentService{}

// CreatePayment helps create a payment
func (s *PaymentService) CreatePayment(ctx context.Context, c *connect.Request[payment.CreatePaymentRequest]) (*connect.Response[payment.CreatePaymentResponse], error) {
	req := c.Msg

	correlationID := req.GetCorrelationId()
	identity, err := s.actorSystem.GrainIdentity(ctx, correlationID, func(ctx context.Context) (goakt.Grain, error) {
		return grain.NewPaymentGrain(), nil
	})

	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}

	reply, err := s.actorSystem.AskGrain(ctx, identity, &payment.CreatePaymentRequest{
		CorrelationId: correlationID,
		Amount:        req.GetAmount(),
	}, time.Second)

	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}

	switch x := reply.(type) {
	case *payment.CreatePaymentResponse:
		return connect.NewResponse(x), nil
	case *payment.Payment:
		return connect.NewResponse(&payment.CreatePaymentResponse{Payment: x}), nil
	default:
		err := fmt.Errorf("invalid reply=%s", reply.ProtoReflect().Descriptor().FullName())
		return nil, connect.NewError(connect.CodeInternal, err)
	}
}

// GetPayment retrieves a payment by correlation ID
func (s *PaymentService) GetPayment(ctx context.Context, c *connect.Request[payment.GetPaymentRequest]) (*connect.Response[payment.GetPaymentResponse], error) {
	req := c.Msg

	correlationID := req.GetCorrelationId()
	identity, err := s.actorSystem.GrainIdentity(ctx, correlationID, func(ctx context.Context) (goakt.Grain, error) {
		return grain.NewPaymentGrain(), nil
	})

	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}

	reply, err := s.actorSystem.AskGrain(ctx, identity, &payment.GetPaymentRequest{
		CorrelationId: correlationID,
	}, time.Second)

	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}

	switch x := reply.(type) {
	case *payment.Payment:
		return connect.NewResponse(&payment.GetPaymentResponse{
			Payment: x,
			Found:   true,
		}), nil
	case *payment.GetPaymentResponse:
		return connect.NewResponse(x), nil
	default:
		err := fmt.Errorf("invalid reply=%s", reply.ProtoReflect().Descriptor().FullName())
		return nil, connect.NewError(connect.CodeInternal, err)
	}
}

// ListPayments lists all payments with pagination
func (s *PaymentService) ListPayments(ctx context.Context, c *connect.Request[payment.ListPaymentsRequest]) (*connect.Response[payment.ListPaymentsResponse], error) {
	req := c.Msg

	identity, err := s.actorSystem.GrainIdentity(ctx, "payment-list", func(ctx context.Context) (goakt.Grain, error) {
		return grain.NewPaymentGrain(), nil
	})

	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}

	reply, err := s.actorSystem.AskGrain(ctx, identity, &payment.ListPaymentsRequest{
		Limit:  req.GetLimit(),
		Offset: req.GetOffset(),
	}, time.Second)

	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}

	switch x := reply.(type) {
	case *payment.ListPaymentsResponse:
		return connect.NewResponse(x), nil
	default:
		err := fmt.Errorf("invalid reply=%s", reply.ProtoReflect().Descriptor().FullName())
		return nil, connect.NewError(connect.CodeInternal, err)
	}
}

// Start starts the service
func (s *PaymentService) Start() {
	go func() {
		s.listenAndServe()
	}()
}

// Stop stops the service
func (s *PaymentService) Stop(ctx context.Context) error {
	return s.server.Shutdown(ctx)
}

// listenAndServe starts the http server
func (s *PaymentService) listenAndServe() {
	// create a http service mux
	mux := http.NewServeMux()
	// create the resource and handler
	path, handler := paymentconnect.NewPaymentServiceHandler(s)
	mux.Handle(path, handler)
	// create the address
	serverAddr := fmt.Sprintf(":%d", s.port)
	// create a http server instance
	server := &http.Server{
		Addr:              serverAddr,
		ReadTimeout:       3 * time.Second,
		ReadHeaderTimeout: time.Second,
		WriteTimeout:      time.Second,
		IdleTimeout:       1200 * time.Second,
		Handler: h2c.NewHandler(mux, &http2.Server{
			IdleTimeout: 1200 * time.Second,
		}),
	}

	// set the server
	s.server = server
	// listen and service requests
	if err := s.server.ListenAndServe(); err != nil {
		if errors.Is(err, http.ErrServerClosed) {
			return
		}
		s.logger.Panic(errors.Wrap(err, "failed to start actor-remoting service"))
	}
}
