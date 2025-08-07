package grain

import (
	"context"

	"github.com/tochemey/goakt/v3/log"

	"time"

	"github.com/tochemey/goakt/v3/actor"

	"github.com/kevenmiano/rinha2025/database"
	payment "github.com/kevenmiano/rinha2025/gen"
	"github.com/kevenmiano/rinha2025/model"
	"go.uber.org/atomic"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type PaymentGrain struct {
	id      string
	state   *atomic.Pointer[model.Payment]
	storage database.Store
	logger  log.Logger
}

var _ actor.Grain = (*PaymentGrain)(nil)

func (x *PaymentGrain) OnActivate(ctx context.Context, props *actor.GrainProps) error {
	correlationID := props.Identity().Name()
	x.state = atomic.NewPointer(model.NewPayment(correlationID, 0, time.Now()))
	actorSystem := props.ActorSystem()
	x.storage = actorSystem.Extension(database.StateStoreID).(database.Store)
	recoveredState, err := x.storage.GetState(ctx, correlationID)
	if err != nil {
		return err
	}

	x.state.Store(recoveredState)
	x.logger = actorSystem.Logger()
	return nil
}

func (x *PaymentGrain) OnReceive(ctx *actor.GrainContext) {
	switch msg := ctx.Message().(type) {
	case *payment.CreatePaymentRequest:
		x.logger.Info("creating payment...")
		state := x.state.Load()

		if !state.RequestedAt().Equal(time.Now()) {
			x.logger.Infof("payment=%s has been created already", state.CorrelationID())
			ctx.Response(&payment.CreatePaymentResponse{
				Success:      false,
				ErrorMessage: "Payment already exists",
			})
			return
		}

		correlationID := msg.GetCorrelationId()
		amount := msg.GetAmount()

		state.SetAmount(amount)
		state.SetRequestedAt(time.Now())

		ctx.Response(&payment.CreatePaymentResponse{
			Payment: &payment.Payment{
				CorrelationId: correlationID,
				Amount:        amount,
				RequestedAt:   timestamppb.New(state.RequestedAt()),
			},
			Success: true,
		})

	case *payment.GetPaymentRequest:
		x.logger.Info("getting payment...")
		state := x.state.Load()

		if state.RequestedAt().Equal(time.Now()) {
			ctx.Response(&payment.GetPaymentResponse{
				Found: false,
			})
			return
		}

		ctx.Response(&payment.GetPaymentResponse{
			Payment: &payment.Payment{
				CorrelationId: state.CorrelationID(),
				Amount:        state.Amount(),
				RequestedAt:   timestamppb.New(state.RequestedAt()),
			},
			Found: true,
		})

	case *payment.ListPaymentsRequest:
		x.logger.Info("listing payments...")
		ctx.Response(&payment.ListPaymentsResponse{
			Payments:   []*payment.Payment{},
			TotalCount: 0,
		})

	default:
		ctx.Unhandled()
	}
}

func (x *PaymentGrain) OnDeactivate(ctx context.Context, _ *actor.GrainProps) error {
	underlying := x.state.Load()
	return x.storage.WriteState(ctx, underlying)
}

func NewPaymentGrain() *PaymentGrain {
	return &PaymentGrain{
		state: atomic.NewPointer(model.NewPayment("", 0, time.Now())),
	}
}
