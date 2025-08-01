package bill

import (
	"github.com/google/uuid"
	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/workflow"
	"time"
)

const (
	CloseBillSignal = "close-bill"
	AddItemSignal   = "add-item"
)

func MainBillWorkflow(ctx workflow.Context, request *CreateBillRequest) error {
	id := workflow.GetInfo(ctx).WorkflowExecution.ID

	var items []LineItem
	for _, item := range request.Items {
		items = append(items, LineItem{
			Id:     uuid.New().String(),
			BillId: id,
			Name:   item.Name,
			Amount: item.Amount,
		})
	}

	bill := Bill{
		Id:        id,
		Status:    Open,
		Currency:  request.Currency,
		Name:      request.Name,
		Total:     0.0,
		LineItems: items,
		CreatedAt: time.Now(),
	}

	logger := workflow.GetLogger(ctx)

	ctx = workflow.WithActivityOptions(ctx, workflow.ActivityOptions{
		StartToCloseTimeout: time.Second * 10,
		RetryPolicy: &temporal.RetryPolicy{
			InitialInterval: time.Second,
			MaximumAttempts: 3,
		},
	})

	if err := workflow.ExecuteActivity(ctx, SaveBillActivity, bill).Get(ctx, nil); err != nil {
		return err
	}

	closeChan := workflow.GetSignalChannel(ctx, CloseBillSignal)
	addItemChan := workflow.GetSignalChannel(ctx, AddItemSignal)
	for {
		selector := workflow.NewSelector(ctx)

		selector.AddReceive(closeChan, func(c workflow.ReceiveChannel, more bool) {
			if !more {
				return
			}

			var closeRequest CloseBillRequest
			c.Receive(ctx, &closeRequest)

			if bill.Status == Closed {
				logger.Warn("Bill already closed")

				return
			}

			totalAmount := 0.0
			for _, item := range bill.LineItems {
				totalAmount += item.Amount
			}

			bill.Total = totalAmount
			bill.Status = Closed
			bill.ClosedAt = closeRequest.Date

			_ = workflow.ExecuteActivity(ctx, CloseBillActivity, bill).Get(ctx, nil)
		})

		selector.AddReceive(addItemChan, func(c workflow.ReceiveChannel, more bool) {
			if !more {
				return
			}

			if bill.Status == Closed {
				logger.Warn("Bill already closed")

				return
			}

			var itemRequest CreateBillRequestItem
			c.Receive(ctx, &itemRequest)

			billItem := LineItem{
				Id:     uuid.New().String(),
				BillId: id,
				Name:   itemRequest.Name,
				Amount: itemRequest.Amount,
			}
			bill.LineItems = append(bill.LineItems, billItem)

			_ = workflow.ExecuteActivity(ctx, AddItemActivity, billItem).Get(ctx, nil)
		})

		selector.Select(ctx)

		if bill.Status == Closed {
			break
		}
	}

	return nil
}
