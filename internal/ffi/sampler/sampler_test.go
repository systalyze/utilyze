package sampler

import (
	"errors"
	"math"
	"strconv"
	"strings"
	"testing"
	"unsafe"
)

func TestPollRejectsOutOfRangeDeviceID(t *testing.T) {
	var handle byte
	s := &Sampler{handle: samplerHandle(unsafe.Pointer(&handle)), metricCount: 1}
	oldPoll := utlzSamplerPoll
	t.Cleanup(func() { utlzSamplerPoll = oldPoll })
	utlzSamplerPoll = func(samplerHandle, int32, []float64, int32, *int32, *int32, *int32) int32 {
		t.Error("native poll called for an invalid device ID")
		return 0
	}
	ids := []int{-1}
	if strconv.IntSize > 32 {
		tooLarge := int64(math.MaxInt32) + 1
		ids = append(ids, int(tooLarge))
	}
	for _, id := range ids {
		snapshot, err := s.Poll(id)
		if err == nil || !strings.Contains(err.Error(), "invalid device ID") {
			t.Errorf("Poll(%d) error = %v; want invalid device ID", id, err)
		}
		if snapshot != (Snapshot{}) {
			t.Errorf("Poll(%d) snapshot = %+v; want empty snapshot", id, snapshot)
		}
	}
}

func TestPollPassesValidDeviceIDsToSampler(t *testing.T) {
	var handle byte
	s := &Sampler{handle: samplerHandle(unsafe.Pointer(&handle)), metricCount: 1}
	oldPoll := utlzSamplerPoll
	t.Cleanup(func() { utlzSamplerPoll = oldPoll })
	var received int32
	utlzSamplerPoll = func(_ samplerHandle, id int32, _ []float64, _ int32, _, _, _ *int32) int32 {
		received = id
		return 0
	}
	for _, id := range []int{0, math.MaxInt32} {
		received = -1
		_, err := s.Poll(id)
		if received != int32(id) || !errors.Is(err, ErrSamplerPollEmpty) {
			t.Errorf("Poll(%d): native ID = %d, error = %v; want same ID and ErrSamplerPollEmpty", id, received, err)
		}
	}
}

func TestPollPreservesSamplerStateErrorsForInvalidID(t *testing.T) {
	var handle byte
	for _, tc := range []struct {
		name    string
		sampler *Sampler
		want    error
	}{
		{"uninitialized", &Sampler{}, ErrSamplerNotInitialized},
		{"no metrics", &Sampler{handle: samplerHandle(unsafe.Pointer(&handle))}, ErrSamplerNoMetrics},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := tc.sampler.Poll(-1)
			if !errors.Is(err, tc.want) {
				t.Errorf("Poll(-1) error = %v; want %v", err, tc.want)
			}
		})
	}
}
