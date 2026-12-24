package main

import (
	"fmt"
	"log"
	"os"
)


func read (){
	// file, err := os.Open("policy.example.yaml")

	// if err != nil {
	// 	log.Fatal(err)
	// 	return 
	// }

	data, err := os.ReadFile("policy.example.yaml")

	if err != nil {
		log.Fatal(err)
		return
	}

	fmt.Println(string(data))

	return 






}

func main (){

	read()
}


