package bill

import (
	"context"
	"encore.app/db"
	"encore.dev/beta/errs"
	"errors"
	"github.com/google/uuid"
	"go.temporal.io/sdk/client"
	"gorm.io/gorm"
	"log"
	"time"
)

// encore:api public method=POST path=/bill
func CreateBill(ctx context.Context, request *CreateBillRequest) (*CreateBillResponse, error) {
	if !request.Currency.IsValid() {
		return nil, &errs.Error{
			Code:    errs.InvalidArgument,
			Message: "Bill is closed",
		}
	}

	workflowId := uuid.New().String()

	c, err := client.Dial(client.Options{})
	if err != nil {
		return nil, err
	}
	defer c.Close()

	wo := client.StartWorkflowOptions{
		ID:        workflowId,
		TaskQueue: "fees-task-queue",
	}

	_, err = c.ExecuteWorkflow(ctx, wo, MainBillWorkflow, request)
	if err != nil {
		return nil, err
	}

	return &CreateBillResponse{
		Id: workflowId,
	}, nil
}

// encore:api public method=POST path=/bill/:id/item
func AddItem(ctx context.Context, id string, request *CreateBillRequestItem) error {
	c, err := client.Dial(client.Options{})
	if err != nil {
		return err
	}
	defer c.Close()

	return c.SignalWorkflow(ctx, id, "", AddItemSignal, &request)
}

// encore:api public method=POST path=/bill/:id/close
func CloseBill(ctx context.Context, id string) error {
	c, err := client.Dial(client.Options{})
	if err != nil {
		return err
	}
	defer c.Close()

	closeRequest := CloseBillRequest{
		Date: time.Now(),
	}

	return c.SignalWorkflow(ctx, id, "", CloseBillSignal, &closeRequest)
}

// encore:api public method=GET path=/bills
func ListBills(ctx context.Context) (*BaseResponse, error) {
	var bills []Bill

	err := db.GetInstance().WithContext(ctx).Find(&bills).Error
	if err != nil {
		return nil, err
	}

	response := BaseResponse{
		Bills: bills,
	}

	return &response, nil
}

// encore:api public method=GET path=/bill/:id
func GetBill(ctx context.Context, id string) (*Bill, error) {
	parsedId, _ := uuid.Parse(id)

	var bill Bill
	err := db.GetInstance().WithContext(ctx).First(&bill, parsedId).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, &errs.Error{
				Code:    errs.NotFound,
				Message: "Bill not found",
			}
		}

		log.Fatal("Database error:", err)

		return nil, err
	}

	return &bill, nil
}

func (c Currency) IsValid() bool {
	return c == CurrencyGEL || c == CurrencyUSD
}
