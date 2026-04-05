package main

import (
	"context"
	"fmt"
	"time"
)

func main() {
	specs := []JobSpec{
		{Kind: KindFetch, ID: 1},
		{Kind: KindParse, ID: 2},
		{Kind: KindStore, ID: 3},
		{Kind: KindReport, ID: 4},
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	out, err := ProcessWithPool(ctx, specs, 2, len(specs))
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Println(out)
}
