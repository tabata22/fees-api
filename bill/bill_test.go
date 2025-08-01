package bill

import (
	"errors"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"go.temporal.io/sdk/testsuite"
	"testing"
	"time"
)

func Test_MainBillWorkflow_ActivityFails(t *testing.T) {
	var ts testsuite.WorkflowTestSuite
	env := ts.NewTestWorkflowEnvironment()

	env.OnActivity(SaveBillActivity, mock.Anything, mock.Anything).Return(
		errors.New("SimpleActivityFailure"))

	billRequest := &CreateBillRequest{
		Name:     "Bill-111",
		Currency: CurrencyGEL,
	}

	env.ExecuteWorkflow(MainBillWorkflow, billRequest)

	require.True(t, env.IsWorkflowCompleted())
	require.Error(t, env.GetWorkflowError())
}

func Test_MainBillWorkflow_Save(t *testing.T) {
	var ts testsuite.WorkflowTestSuite
	env := ts.NewTestWorkflowEnvironment()

	billRequest := &CreateBillRequest{
		Name:     "Bill-111",
		Currency: CurrencyGEL,
		Items:    make([]CreateBillRequestItem, 0),
	}

	env.OnActivity(SaveBillActivity, mock.Anything, mock.Anything).
		Run(func(args mock.Arguments) {
			bill := args.Get(1).(*Bill)
			require.Equal(t, billRequest.Name, bill.Name)
			require.Equal(t, billRequest.Currency, bill.Currency)
			require.Equal(t, 0, len(bill.LineItems))
		}).
		Return(nil)

	env.ExecuteWorkflow(MainBillWorkflow, billRequest)

	require.True(t, env.IsWorkflowCompleted())
	require.Error(t, env.GetWorkflowError())
}

func Test_AddItem_Signal(t *testing.T) {
	var ts testsuite.WorkflowTestSuite
	env := ts.NewTestWorkflowEnvironment()

	itemRequest := &CreateBillRequestItem{Name: "Bill-Item-111", Amount: 200}

	env.OnActivity(SaveBillActivity, mock.Anything, mock.Anything).Return(nil)
	env.OnActivity(AddItem, mock.Anything, mock.Anything).
		Run(func(args mock.Arguments) {
			lineItem := args.Get(1).(*LineItem)
			require.Equal(t, itemRequest.Name, lineItem.Name)
			require.Equal(t, itemRequest.Amount, lineItem.Amount)
		}).
		Return(nil)

	env.RegisterDelayedCallback(func() {
		env.SignalWorkflow(AddItemSignal, &itemRequest)
	}, time.Second)

	billRequest := &CreateBillRequest{Name: "Bill-111", Currency: CurrencyGEL}
	env.ExecuteWorkflow(MainBillWorkflow, billRequest)

	require.True(t, env.IsWorkflowCompleted())
	require.NoError(t, env.GetWorkflowError())
}

func Test_CloseBill_Signal(t *testing.T) {
	var ts testsuite.WorkflowTestSuite
	env := ts.NewTestWorkflowEnvironment()

	env.OnActivity(SaveBillActivity, mock.Anything, mock.Anything).Return(nil)
	env.OnActivity(CloseBillActivity, mock.Anything, mock.Anything).
		Run(func(args mock.Arguments) {
			bill := args.Get(1).(*Bill)
			require.Equal(t, Closed, bill.Status)
		}).
		Return(nil)

	closeRequest := &CloseBillRequest{Date: time.Now()}
	env.RegisterDelayedCallback(func() {
		env.SignalWorkflow(CloseBillSignal, &closeRequest)
	}, time.Second)

	billRequest := &CreateBillRequest{
		Name:     "Bill-111",
		Currency: CurrencyGEL,
	}

	env.ExecuteWorkflow(MainBillWorkflow, billRequest)

	require.True(t, env.IsWorkflowCompleted())
	require.NoError(t, env.GetWorkflowError())
}
