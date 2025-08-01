package temporal

import (
	"encore.app/bill"
	"go.temporal.io/sdk/client"
	"go.temporal.io/sdk/worker"
	"log"
)

func init() {
	go func() {
		temporalClient, err := client.Dial(client.Options{
			HostPort: "localhost:7233",
		})

		if err != nil {
			log.Fatal("Unable to create Temporal client", err)
		}

		defer temporalClient.Close()

		w := worker.New(temporalClient, "fees-task-queue", worker.Options{})

		w.RegisterWorkflow(bill.MainBillWorkflow)

		w.RegisterActivity(bill.SaveBillActivity)
		w.RegisterActivity(bill.AddItemActivity)
		w.RegisterActivity(bill.CloseBillActivity)

		err = w.Run(worker.InterruptCh())
		if err != nil {
			log.Fatalln("Unable to start worker", err)
		}
	}()
}
