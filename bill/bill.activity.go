package bill

import (
	"context"
	"encore.app/db"
	"log"
)

func SaveBillActivity(ctx context.Context, bill *Bill) error {
	err := db.GetInstance().WithContext(ctx).Create(bill).Error
	if err != nil {
		log.Printf("can't create bill", err)

		return err
	}

	return nil
}

func AddItemActivity(ctx context.Context, billItem *LineItem) error {
	err := db.GetInstance().WithContext(ctx).Create(billItem).Error
	if err != nil {
		log.Printf("can't create bill line item", err)

		return err
	}

	return nil
}

func CloseBillActivity(ctx context.Context, bill *Bill) error {
	err := db.GetInstance().WithContext(ctx).Save(bill).Error
	if err != nil {
		log.Printf("can't save bill", err)

		return err
	}

	return nil
}
