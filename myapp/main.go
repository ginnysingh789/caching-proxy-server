package main

import (
	"cache-proxy/mypackages"
	"fmt"
	"net/http"
)

func main() {
	//Take user input
	mypackages.CreateRedisCilent()
	checkserverstaus := mypackages.TakeUserInput()
	if checkserverstaus {
		return
	}
	fmt.Println("Server starts -->http://localhost:3000")
	http.HandleFunc("/", mypackages.Endpoint)
	//Start the server
	err := http.ListenAndServe(":3000", nil)
	if err != nil {
		fmt.Println("error in the backend")

	}

}
