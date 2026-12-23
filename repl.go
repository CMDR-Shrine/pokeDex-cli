package main


import (

	"strings"

)


func cleanInput(text string) []string {
	//split usr input to slice based on whitespace
	// and lowercase input and trim leading/trailing whitespace


	var thang []string

	text = strings.ToLower(text)
	thang = strings.Fields(text)

	return thang

}
