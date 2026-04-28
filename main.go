package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/xuri/excelize/v2"
)

func main(){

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
	fmt.Println("HEADER MAP :")
	for headerName, colIndex := range headerMap{
		fmt.Printf("%s -> %d\n", headerName, colIndex)
		fmt.Println("===============")
	}

	for i := 14; i < len(rows); i++{
		row := rows[i]

		fab_vendor_index := headerMap["FABRIC VENDOR"]

		if fab_vendor_index < len(row){
			fab_vendor := row[fab_vendor_index]
			if fab_vendor != ""{
				fmt.Printf("This Fabric Vendor is: %s\n", fab_vendor)
				fmt.Println("-------------------")
			}
		}	
	}

}