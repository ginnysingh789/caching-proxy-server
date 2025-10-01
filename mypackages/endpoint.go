package mypackages

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/redis/go-redis/v9"
)

func Endpoint(w http.ResponseWriter, r *http.Request) {
	cilent := &http.Client{
		Timeout: 10 * time.Second,
	}
	//Create ctx
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	//check redis have value or not before making new call

	//You have to the generate the new request
	targetUrl := ShareableOrigin + r.RequestURI
	fmt.Println("Target url -> ", targetUrl)

	//Create a new request

	//Check redis have the data or not
	cache, err := RedisCilent.Get(ctx, r.RequestURI).Result()
	if err == redis.Nil {
		fmt.Println("Api call made ")
		req, err := http.NewRequest(r.Method, targetUrl, r.Body)
		if err != nil {
			fmt.Println("Error in creating a request", err)
			return
		}
		//Copy the header from the original url to the target url
		for key, value := range r.Header {
			req.Header[key] = value
		}
		//
		response, err := cilent.Do(req)
		if err != nil {
			fmt.Println("Error in the request ", err)
			return
		}

		defer response.Body.Close()
		//Read the response
		body, err := io.ReadAll(response.Body)
		if err != nil {
			fmt.Println("Error in reading the response body", err)

		}

		for key, value := range response.Header {
			w.Header()[key] = value
		}

		w.WriteHeader(response.StatusCode) // Write the status code to the response
		w.Write(body)
		contentType := response.Header.Get("Content-Type")
		if contentType == "application/json" {
			// Store the JSON response in Redis
			redisErr := RedisCilent.Set(ctx, r.RequestURI, body, 10*time.Minute).Err()
			if redisErr != nil {
				fmt.Println("Error in setting the Redis value:", redisErr)
			}
		}
	} else if err != nil {
		fmt.Println(err)
	} else {
		fmt.Println("Data fetched from Redis ")
		w.Write([]byte(cache))

	}

}
