package sampler

import (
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
	utlzSamplerPoll = func(samplerHandle, int32, []float64, int32, *int32, *int32, *int32) int32 { return 0 }
	ids := []int{-1}
	if strconv.IntSize > 32 {
		tooLarge := int64(math.MaxInt32) + 1
		ids = append(ids, int(tooLarge))
	}
	for _, id := range ids {
		_, err := s.Poll(id)
		if err == nil || !strings.Contains(err.Error(), "invalid device ID") {
			t.Errorf("Poll(%d) error = %v; want invalid device ID", id, err)
		}
	}
}
