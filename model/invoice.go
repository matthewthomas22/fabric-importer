package model

// "database/sql"

type Invoice struct {
	Zroh 		string
	FabVendor   string
	FabInvNo    string
	PR          string
	FabInvPO    string
	ETD         string
	ETA         string
	FabReceived string
	Details 	[]InvoiceDetail
}

type InvoiceDetail struct {
	IdInv          int         //id_inv
	Zroh           string      //zroh
	FabContentInv  string      //fab_content_inv
	MicroCount     string      //micro_count
	FabPrice       string     //fab_price
	FabQtyInv      string     //fab_qty_inv
	FabQtyReceived string //fab_qty_received
	Remark         string      //remark
	AutoTestVal    string     //auto_test_val
	FabInvPo       string      //fab_inv_po
	RemarkTest     string      //remark_test
}