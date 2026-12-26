package ports_test

import (
	"math"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/LiquidCats/paw/internal/kernel/ports"
)

type stringer string

func (s stringer) String() string { return string(s) }

func TestFieldInt(t *testing.T) {
	for _, v := range []int64{0, 1, -1, math.MaxInt64, math.MinInt64} {
		f := ports.Int64("k", v)
		assert.Equal(t, ports.KindInt, f.Kind())
		assert.Equal(t, v, f.Int())
		assert.Equal(t, v, ports.Of("k", v).Int())
		assert.Equal(t, v, ports.Int("k", int(v)).Int())
	}
}

func TestFieldUintSaturatesAsInt(t *testing.T) {
	tests := []struct {
		name string
		in   uint64
		want int64
	}{
		{"zero", 0, 0},
		{"max int64", math.MaxInt64, math.MaxInt64},
		{"max int64 + 1", math.MaxInt64 + 1, math.MaxInt64},
		{"max uint64", math.MaxUint64, math.MaxInt64},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := ports.Uint64("k", tt.in)
			assert.Equal(t, tt.in, f.Uint())
			assert.Equal(t, tt.want, f.Int())
			assert.Equal(t, time.Duration(tt.want), f.Dur())
		})
	}
}

func TestFieldNegativeClampsAsUint(t *testing.T) {
	assert.Equal(t, uint64(0), ports.Int64("k", -1).Uint())
	assert.Equal(t, uint64(0), ports.Int64("k", math.MinInt64).Uint())
	assert.Equal(t, uint64(0), ports.Dur("k", -time.Second).Uint())
	assert.Equal(t, uint64(math.MaxInt64), ports.Int64("k", math.MaxInt64).Uint())
}

func TestFieldDur(t *testing.T) {
	for _, d := range []time.Duration{0, time.Second, -time.Second, math.MaxInt64, math.MinInt64} {
		assert.Equal(t, d, ports.Dur("k", d).Dur())
	}
}

func TestFieldScalars(t *testing.T) {
	assert.InDelta(t, 1.5, ports.Float64("k", 1.5).Float(), 0)
	assert.True(t, math.IsNaN(ports.Float64("k", math.NaN()).Float()))
	assert.True(t, ports.Bool("k", true).Bool())
	assert.False(t, ports.Bool("k", false).Bool())
	assert.Equal(t, "v", ports.Of("k", "v").Str())
}

func TestStringer(t *testing.T) {
	assert.Equal(t, "x", ports.Stringer("k", stringer("x")).Str())
	assert.NotPanics(t, func() { assert.Equal(t, "<nil>", ports.Stringer("k", nil).Str()) })
}

func TestBytesCopies(t *testing.T) {
	b := []byte("abc")
	f := ports.Bytes("k", b)
	b[0] = 'X'
	assert.Equal(t, "abc", f.Str())
	assert.Empty(t, ports.Bytes("k", nil).Str())
}

func TestValue(t *testing.T) {
	assert.Equal(t, "s", ports.Str("k", "s").Value())
	assert.Equal(t, int64(-3), ports.Int("k", -3).Value())
	assert.Equal(t, uint64(math.MaxUint64), ports.Uint64("k", math.MaxUint64).Value())
	assert.Equal(t, time.Second, ports.Dur("k", time.Second).Value())
	assert.Equal(t, "b", ports.Bytes("k", []byte("b")).Value())
	assert.Equal(t, 7, ports.Any("k", 7).Value())
}

func TestOfDoesNotAllocate(t *testing.T) {
	var sink ports.Field
	assert.Zero(t, testing.AllocsPerRun(100, func() { sink = ports.Of("k", "v") }))
	assert.Zero(t, testing.AllocsPerRun(100, func() { sink = ports.Of("k", 42) }))
	_ = sink
}
