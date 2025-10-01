package mypackages

import (
	"flag"
)

var ShareableOrigin string
var ShareablePort string
var showserverstatus bool

func TakeUserInput() bool {
	port := flag.String("port", "3000", "Enter the port number")
	origin := flag.String("origin", "https://fake-json-api.mock.beeceptor.com", "Enter the origin url")
	cache := flag.Bool("cache", false, "To clear the cache of redis ")
	flag.Parse()
	if *cache {
		ClearRedisCache()
		return true

	} else {

		ShareableOrigin = *origin
		ShareablePort = *port
	}

	return false

}
