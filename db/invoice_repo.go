package db

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"fabric-importer/model"
)

func NewNullString( s string ) sql.NullString{
	if(len(s) == 0){
		return sql.NullString{Valid: false}
	}

	return sql.NullString{String: s, Valid: true }
}

func InsertInvoices(db *sql.DB, invoices []model.Invoice) error{
	if len(invoices) == 0{
		return nil
	}

	// Adding timeout so app wont hang indefinitely
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	tx, err := db.BeginTx(ctx, nil)
	if err != nil{
		return fmt.Errorf("Failed to begin transaction: %w", err)
	}

	// Ensure rollback happens if  the function exits early without commiting
	defer tx.Rollback()

	query := `
		INSERT INTO t_invoice(
			fab_vendor, 
			fab_inv_no, 
			pr, 
			fab_inv_po, 
			etd, 
			eta, 
			fab_received
		)VALUES(
			$1, $2, $3, $4, $5, $6, $7
		)
	`

	stmt, err:= tx.PrepareContext(ctx, query)
	if err != nil{
		return fmt.Errorf("failed to prepare Statement: %w", err)
	}

	defer stmt.Close()

	for _, inv := range invoices{
		_, err := stmt.ExecContext(ctx, 
			NewNullString(inv.FabVendor),
			NewNullString(inv.FabInvNo),
			NewNullString(inv.PR),
			NewNullString(inv.FabInvPO),
			NewNullString(inv.ETD),
			NewNullString(inv.ETA),
			NewNullString(inv.FabReceived),
		)
		if err != nil{
			return fmt.Errorf("insert failed for invoice %s: %w", inv.FabInvPO, err)
		}
	}

	if err = tx.Commit();err != nil{
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil


}