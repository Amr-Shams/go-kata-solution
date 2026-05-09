package main

import (
	"context"
	"log/slog"
	"strconv"
	"time"

	"github.com/Amr-Shams/test/order"
	"github.com/Amr-Shams/test/profile"
	"golang.org/x/sync/errgroup"
)

//
// import "slices"
//
// const (
// 	NUM_HASH_FUNC = 4
// )
//
// var (
// 	hashAlgos hashAlgorithims
// )
//
// func main() {
// 	// start with minimal
// 	// it can be much better and clean way but this is fine for now
// 	hashAlgos.hashFuncs = append(hashAlgos.hashFuncs, hash1)
// 	hashAlgos.hashFuncs = append(hashAlgos.hashFuncs, hash2)
// 	hashAlgos.hashFuncs = append(hashAlgos.hashFuncs, hash3)
// 	hashAlgos.hashFuncs = append(hashAlgos.hashFuncs, hash4)
// }
//
// type Option func(key int) int
//
// func hash1(key int) int {
// 	return key % 10
// }
// func hash2(key int) int {
// 	return key % 15
// }
// func hash3(key int) int {
// 	return key % 50
// }
// func hash4(key int) int {
// 	return key % 1023
// }
//
// type hashAlgorithims struct {
// 	hashFuncs []Option
// }
//
// // count min sketch for jwts
// type TinyLFU struct {
// 	Matrix           []map[int]int
// 	AddmissionWindow map[int]int
// 	CachedInts       map[int]int
// }
//
// func NewCountMinSketch(maxSize, numCounters, bufferItems int) *TinyLFU {
// 	matrix := make([]map[int]int, NUM_HASH_FUNC)
// 	for range NUM_HASH_FUNC {
// 		rows := make(map[int]int, numCounters)
// 		matrix = append(matrix, rows)
// 	}
// 	return &TinyLFU{Matrix: matrix, AddmissionWindow: make(map[int]int, bufferItems), CachedInts: make(map[int]int, maxSize)}
// }
// func (t *TinyLFU) incr(key int) error {
// 	for i, hash := range hashAlgos.hashFuncs {
// 		freq := t.apply(hash, key)
// 		if idx, ok := t.Matrix[i][freq]; ok {
// 			// incr the value and reset the counter
// 			freq++
// 			t.Matrix[i][idx] = freq
// 		}
// 	}
// 	return nil
// }
// func (t *TinyLFU) get(key int) int {
// 	values := make([]int, NUM_HASH_FUNC)
// 	for i, hash := range hashAlgos.hashFuncs {
// 		freq := t.apply(hash, key)
// 		if _, ok := t.Matrix[i][freq]; ok {
// 			values[i] = freq
// 		} else {
// 			return -1
// 		}
// 	}
// 	return slices.Min(values)
// }
//
// func (t *TinyLFU) accept(key int) {
// 	// check if we have enough freq of that key in the addmition window
// 	freq, ok := t.AddmissionWindow[key]
// 	if !ok {
// 		// check if we have it in the cachedInts
// 		freq, ok = t.CachedInts[key]
// 		// just incr
// 		t.incr(key)
// 		return
// 	} else {
// 		// not there check if we can upgrade to the higher cachedInts and entier our matrix
// 		// reject it
// 		if freq < len(t.AddmissionWindow)/2 {
// 			return
// 		}
// 	}
// }
//
// func (t *TinyLFU) apply(hashing Option, key int) int {
// 	return hashing(key)
// }

type UserAggregator struct {
	orderService   order.Service
	profileService profile.Service
	timeout        time.Duration
	logger         *slog.Logger
}
type AggregatedProfile struct {
	Name string
	Cost float64
}

type Option func(ua *UserAggregator)

func WithLogger(l *slog.Logger) Option {
	return func(ua *UserAggregator) {
		ua.logger = l
	}
}
func WithTimeout(t time.Duration) Option {
	return func(ua *UserAggregator) {
		ua.timeout = t
	}
}

func NewUserAggregator(os order.Service, ps profile.Service, opts ...Option) *UserAggregator {
	ua := &UserAggregator{orderService: os, profileService: ps, logger: slog.Default()}
	for _, opt := range opts {
		opt(ua)
	}
	return ua
}

func (ua *UserAggregator) Aggregate(ctx context.Context, inputId int) ([]*AggregatedProfile, error) {
	var (
		localCtx context.Context
		cancel   context.CancelFunc
		pr       *profile.Profile
		or       []*order.Order
		au       []*AggregatedProfile
		g        *errgroup.Group
	)
	id := strconv.Itoa(inputId)
	// optioinal timeout
	if ua.timeout > 0 {
		localCtx, cancel = context.WithTimeout(ctx, ua.timeout)
	} else {
		localCtx, cancel = context.WithCancel(ctx)
	}
	defer cancel()
	ua.logger.Info("starting to aggregate user", "user_id", id)
	// created an error group for the local context
	g, localCtx = errgroup.WithContext(localCtx)
	// i think we should fire the two routines

	g.Go(func() error {
		// get the profile
		var err error
		pr, err = ua.profileService.Get(localCtx, id)
		if err != nil {
			ua.logger.Error("error failed to get profile", "user_id", id, "err", err)
			return err
		}
		return nil
	})
	g.Go(func() error {
		// get the orders
		var err error
		or, err = ua.orderService.GetAll(localCtx, id)
		if err != nil {
			ua.logger.Error("error failed to get orders", "user_id", id, "err", err)
			return err
		}
		return nil
	})

	// wait for the two routines to return
	if err := g.Wait(); err != nil {
		return nil, err
	}
	// get the aggregated profile
	for _, o := range or {
		au = append(au, &AggregatedProfile{
			Name: pr.Name,
			Cost: o.Cost,
		})
	}
	ua.logger.Info("aggregation complete successfully", "user_id", id)
	return au, nil

}
