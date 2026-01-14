package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/redis/go-redis/v9"
)

type CheckDto struct {
	Key string `json:"key"` // must be capitalized to export
}

type ReturnType struct {
	Allowed   bool `json:"allowed"`
	Remaining int  `json:"remaining"`
	Reset_in  int  `json:"reset_in"`
}

func checkRequest(userAddr string) (int, int) {
	key := "ratelimit:" + userAddr
	now := time.Now()
	windowStart := now.Add(-60 * time.Second).UnixNano()
	nowNano := now.UnixNano()

	windowStartString := fmt.Sprintf("%d", windowStart)

	rdb.ZRemRangeByScore(ctx, key, "-inf", windowStartString)

	countCmd := rdb.ZCount(ctx, key, windowStartString, "+inf")

	count := int(countCmd.Val())

	if count < 5 {
		member := fmt.Sprintf("%s:%d", userAddr, nowNano)

		rdb.ZAdd(ctx, key, redis.Z{
			Score:  float64(nowNano),
			Member: member,
		})
	}

	oldest := rdb.ZRangeWithScores(ctx, key, 0, 0).Val()

	if len(oldest) == 0 {
		return count, 60
	}

	// score is the timestamp
	oldestTime := time.Unix(0, int64(oldest[0].Score))

	resetIn := 60 - int(time.Since(oldestTime).Seconds())
	if resetIn < 0 {
		resetIn = 0
	}

	return int(count), resetIn
}

func handler(w http.ResponseWriter, r *http.Request) {

	var incomingData CheckDto
	err := json.NewDecoder(r.Body).Decode(&incomingData)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "invalid JSON"})
		return
	}

	w.Header().Set("Content-Type", "application/json")

	count, oldest := checkRequest(incomingData.Key)

	if count < 5 {
		data := ReturnType{
			Allowed:   true,
			Remaining: 5 - count,
			Reset_in:  oldest,
		}
		json.NewEncoder(w).Encode(data)

	} else if count >= 5 {
		data := ReturnType{
			Allowed:   false,
			Remaining: 5 - count,
			Reset_in:  oldest,
		}
		w.WriteHeader(http.StatusTooManyRequests)
		json.NewEncoder(w).Encode(data)
	}
}

var (
	ctx = context.Background()
	rdb *redis.Client
)

func init() {
	options := redis.Options{
		Addr: "localhost:6379",
	}

	rdb = redis.NewClient(&options)

	if err := rdb.Ping(ctx).Err(); err != nil {
		log.Fatal(err)
	}
}

func main() {

	http.HandleFunc("/check", handler)

	fmt.Println("server running at localhost:3000")
	err := http.ListenAndServe(":3000", nil)
	if err != nil {
		fmt.Println("Server error:", err)
	}

}
