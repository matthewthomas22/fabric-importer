package main

import (
	// "database/sql"

	"fabric-importer/db"
	"fabric-importer/model"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
	"github.com/xuri/excelize/v2"
)

// Helper function to make Code CLEAN
func getCell(row []string, index int) string{

	if index >= len(row){
		return ""
	}

	return strings.TrimSpace(row[index])
}

func formatDate(date string) string{
	excelDate := date

	if excelSerial, err := strconv.ParseFloat(excelDate, 64); err == nil{
		// Excel's epoch is Dec 30, 1899
		anchor := time.Date(1899, 12, 30, 0, 0, 0, 0, time.UTC)
	
		convertedDate := anchor.AddDate(0, 0, int(excelSerial))
	
		newDate:= convertedDate.Format("2006-01-02")
	
		return newDate
	}

	dateOtherFormat, err := time.Parse("01/02/2006", excelDate)
	if err != nil{
		return ""
	}

	return dateOtherFormat.Format("2006-01-02")


}

func printValue(variableName string, value string){
	if value != ""{
		fmt.Printf("%s => %s\n", variableName, value)
	}
}

func main(){

	err := godotenv.Load()
	if err != nil{
		log.Println("no .env files found, using system env")
	}



	database := db.InitDB()
	defer database.Close()

	// Declare Variable to store all invoice
	var invoices []model.Invoice

	// Open Excel File
	file, err := excelize.OpenFile("inventory.xlsx")
	if err != nil{
		log.Fatal(err)
	}

	// Get Sheet Name
	sheetname :=  file.GetSheetName(0)

	fmt.Println("Sheet Name: ", sheetname) 



	rows, err := file.GetRows(sheetname)
	if err != nil{
		log.Fatal(err)
	}

	headers := rows[13]

	headerMap := map[string]int{}

	for colIndex, headerName := range headers{

		cleanHeader := strings.TrimSpace(headerName)

		if cleanHeader != ""{
			headerMap[cleanHeader] = colIndex
		}

	}

	// Print headers first
	// fmt.Println("HEADER MAP :")
	// for headerName, colIndex := range headerMap{
	// 	fmt.Printf("%s -> %d\n", headerName, colIndex)
	// 	fmt.Println("===============")
	// }

	//* 🔷 t_invoice indexes 🔷
	fab_vendor_index := headerMap["FABRIC VENDOR"]
	fab_inv_no_index := headerMap["FABRIC INV. NO."]
	pr_index := headerMap["PR"]
	etd_index := headerMap["ETD / EX. MILL FROM BUYER"]
	eta_index := headerMap["ETA"]
	fab_received_index := headerMap["RECEIVED DATE"]
	// remark := headerMap[ null]
	
	//* 🔷 t_invoice_detail indexes 🔷
	zroh_index := headerMap["ZROH #"]
	fab_content_inv_index := headerMap["CONTENT"]
	micro_count_index := headerMap["MICRON COUNT"]
	fab_price_index := headerMap["UNIT PRICE"]
	fab_qty_inv_index := headerMap["INVOICE ( M )"]
	fab_qty_received_index := headerMap["RECEIVED FAB. ( M )"]
	//remark_index := headerMap["FABRIC INV. PO #"] // null juga gapapa
	// auto_test_val_index := headerMap["FABRIC INV. PO #"]
	fab_inv_po_index := headerMap["FABRIC INV. PO #"]
	// remark_test_index := headerMap["FABRIC INV. PO #"] // Test Shrinkage harusnya
	
	var currentInvoice *model.Invoice

	for i := 14; i < len(rows); i++{
		row := rows[i]

		// 🔷 t_invoice 🔷
		fab_vendor := getCell(row, fab_vendor_index)
		fab_inv_no := getCell(row, fab_inv_no_index)
		pr := getCell(row, pr_index)
		// fab_inv_po := getCell(row, fab_inv_po_index)
		etd_value := getCell(row, etd_index)
		eta_value := getCell(row, eta_index)
		fab_received_value := getCell(row, fab_received_index)

		etd := formatDate(etd_value)
		eta := formatDate(eta_value)
		fab_received := formatDate(fab_received_value)

		// 🔷 t_invoice_detail 🔷
		zroh := getCell(row, zroh_index)
		fab_content_inv := getCell(row, fab_content_inv_index)
		micro_count := getCell(row, micro_count_index)
		fab_price := getCell(row, fab_price_index)
		fab_qty_inv := getCell(row, fab_qty_inv_index)
		fab_qty_received := getCell(row, fab_qty_received_index)
		fab_inv_po := getCell(row, fab_inv_po_index)

		// variabel before buat cek sama atau engga 
		// fab_price_parsed, err := strconv.ParseFloat(fab_price, 64)
		// if err != nil{
		// 	fab_price_parsed = 0
		// }
		// fab_qty_inv_parsed, err := strconv.ParseFloat(fab_qty_inv, 64)
		// if err != nil{
		// 	fab_qty_inv_parsed = 0
		// }
		// fab_qty_received_parsed, err := strconv.ParseFloat(fab_qty_received, 64)
		// if err != nil{
		// 	fab_qty_received_parsed = 0
		// }

		//*			⚠️ NEXT STEP ⚠️
		//* If 7 variable okay dan ndak kosong
		//* jadikan satu object dan push ke dalem sebuah array 

		// 1️⃣ Check Data valid as one row
		
		// 1️⃣ Skip incomplete rows
		if fab_vendor == "" || fab_inv_no == "" || pr == "" || fab_inv_po == "" || etd == "" || eta == "" {
			continue
		}

		detail := model.InvoiceDetail{
			IdInv : 1,
			Zroh : zroh,
			FabContentInv : fab_content_inv,
			MicroCount : micro_count,
			FabPrice : fab_price,
			FabQtyInv : fab_qty_inv,
			FabQtyReceived : fab_qty_received,
			Remark : "remark",
			AutoTestVal : "1.65",
			FabInvPo : fab_inv_po,
			RemarkTest : "TEST SHRINKAGE",
		}

		isSameGroup := currentInvoice != nil && currentInvoice.Zroh == zroh && currentInvoice.FabInvNo == fab_inv_no && currentInvoice.PR == pr 

		if isSameGroup {
			currentInvoice.Details = append(currentInvoice.Details, detail)
		}else{
			if currentInvoice != nil {
				invoices = append(invoices, *currentInvoice)
			}

			currentInvoice = &model.Invoice{
				Zroh: zroh,
				FabVendor : fab_vendor,
				FabInvNo : fab_inv_no,
				PR : pr,
				FabInvPO : "NULL",
				ETD : etd,
				ETA : eta,
				FabReceived : fab_received,
				Details: []model.InvoiceDetail{detail},
			}
		}

		fmt.Printf(
			"ROW %d | ZROH=%s | INV=%s | PR=%s | SAME=%v\n",
			i,
			zroh,
			fab_inv_no,
			pr,
			isSameGroup,
		)

		// // 2️⃣ Create invoice as an object
		// invoice := model.Invoice{
		// 	FabVendor : fab_vendor,
		// 	FabInvNo : fab_inv_no,
		// 	PR : pr,
		// 	FabInvPO : fab_inv_po,
		// 	ETD : etd,
		// 	ETA : eta,
		// 	FabReceived : fab_received,
		// }

		// // 3️⃣ Append to invoices variable to save
		// invoices = append(invoices, invoice)


	}

	if currentInvoice != nil {
		invoices = append(invoices, *currentInvoice)
	}



	fmt.Println("TOTAL INVOICES: ", len(invoices))

	// for _, invoice := range invoices{
	// 	data, _ := json.MarshalIndent(invoice, "", " ")
	// 	fmt.Println(string(data))
	// }

	// err = db.InsertInvoices(database, invoices)
	// if err != nil{
	// 	log.Fatal(err)
	// }

	// fmt.Println("Insert Success")

}