package decider

import (
	"fmt"
	"math"
	"reflect"
	"testing"
	"time"

	"github.com/larsartmann/go-cqrs-lite/event/v4"
	"github.com/larsartmann/go-cqrs-lite/id/v4"
)

type zzPtr struct {
	V int
}

type zzShape struct {
	Name string
}

func TestZZProbe(t *testing.T) {
	shared := &zzPtr{V: 7}
	local, err := time.LoadLocation("Europe/Berlin")
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	cases := []struct {
		name  string
		state any
	}{
		{"plain struct", struct {
			Name string
			N    int
			U    uint64
			B    bool
			F    float64
		}{Name: "x", N: -3, U: math.MaxUint64, B: true, F: 1.5}},
		{"nil slice", struct{ S []string }{}},
		{"empty slice", struct{ S []string }{S: []string{}}},
		{"nil map", struct{ M map[string]int }{}},
		{"empty map", struct{ M map[string]int }{M: map[string]int{}}},
		{"pointer field", struct{ P *zzPtr }{P: shared}},
		{"pointer state", &zzPtr{V: 9}},
		{"time UTC ns", struct{ T time.Time }{T: time.Date(2026, 12, 18, 19, 45, 11, 43159273, time.UTC)}},
		{"time local whole sec", struct{ T time.Time }{T: time.Date(2026, 12, 18, 19, 45, 11, 0, local)}},
		{"time now round0 utc", struct{ T time.Time }{T: now.UTC()}},
		{"time zero", struct{ T time.Time }{}},
		{"nan", struct{ F float64 }{F: math.NaN()}},
		{"neg zero", struct{ F float64 }{F: math.Copysign(0, -1)}},
		{"float32", struct{ F float32 }{F: 0.1}},
		{"nil bytes", struct{ B []byte }{}},
		{"empty bytes", struct{ B []byte }{B: []byte{}}},
		{"array", struct{ A [3]int }{A: [3]int{1, 2, 3}}},
		{"empty struct", struct{}{}},
		{"unexported", struct {
			n int
			N int
		}{n: 5, N: 5}},
		{"any field int", struct{ A any }{A: 1}},
		{"any field struct", struct{ A any }{A: zzShape{Name: "s"}}},
		{"map any", struct{ M map[string]any }{M: map[string]any{"n": 1, "s": "x"}}},
		{"instant", struct{ I event.Instant }{I: event.NewInstant(now)}},
		{"walltime", struct{ W event.WallTime }{W: event.WallTime{}}},
		{"stream id", struct{ ID id.StreamID }{ID: id.NewStreamID()}},
		{"event id", struct{ ID id.EventID }{ID: id.NewEventID()}},
		{"shared ptrs", struct{ A, B *zzPtr }{A: shared, B: shared}},
		{"duration", struct{ D time.Duration }{D: 1500 * time.Microsecond}},
		{"nested", struct {
			Items []struct {
				K string
				T map[int]bool
			}
		}{Items: []struct {
			K string
			T map[int]bool
		}{{K: "a", T: map[int]bool{1: true}}}}},
		{"embedded nil ptr", struct{ E *zzPtr }{}},
		{"ptr map of ptrs", struct {
			M map[string]*zzPtr
		}{M: map[string]*zzPtr{"a": shared}}},
		{"complex", struct{ C complex128 }{C: 1 + 2i}},
		{"chan", struct{ C chan int }{C: make(chan int)}},
		{"func", struct{ F func() }{F: func() {}}},
	}
	fmt.Println("DeepEqual(NaN,NaN) =", reflect.DeepEqual(math.NaN(), math.NaN()))
	for _, tc := range cases {
		typ := reflect.TypeOf(tc.state)
		clone := reflect.New(typ).Interface()
		data, err := (cbzCodec()).Encode(tc.state)
		if err != nil {
			fmt.Printf("%-24s ENCODE ERR %v\n", tc.name, err)
			continue
		}
		if err := (cbzCodec()).Decode(data, clone); err != nil {
			fmt.Printf("%-24s DECODE ERR %v\n", tc.name, err)
			continue
		}
		eq := reflect.DeepEqual(tc.state, reflect.ValueOf(clone).Elem().Interface())
		fmt.Printf("%-24s equal=%-5v bytes=%d  %s\n", tc.name, eq, len(data), cbzDiag(data))
	}
}
