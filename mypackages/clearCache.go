package mypackages

import (
	"context"
	"fmt"
)

func ClearRedisCache() {

	ctx := context.Background()
	fmt.Println("clear cache function")
	err := RedisCilent.FlushDB(ctx).Err()
	if err != nil {
		fmt.Println("There is an error in deleting the cache ", err)
		return
	} else {
		fmt.Println("Cache deleted successfully")
	}

}
