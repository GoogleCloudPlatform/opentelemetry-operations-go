// Copyright 2026 Google LLC
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//      https://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package normalization

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"go.opentelemetry.io/collector/pdata/pcommon"
	"go.opentelemetry.io/collector/pdata/pmetric"
	"go.uber.org/zap"
)

// normalizeFunc builds a point of one type with the given start and end,
// normalizes it, and returns whether it was kept and its resulting start.
type normalizeFunc func(n Normalizer, start, end pcommon.Timestamp) (bool, pcommon.Timestamp)

var pointTypes = map[string]normalizeFunc{
	"number": func(n Normalizer, start, end pcommon.Timestamp) (bool, pcommon.Timestamp) {
		p := pmetric.NewNumberDataPoint()
		p.SetStartTimestamp(start)
		p.SetTimestamp(end)
		p.SetIntValue(1)
		return n.NormalizeNumberDataPoint(p, 1), p.StartTimestamp()
	},
	"histogram": func(n Normalizer, start, end pcommon.Timestamp) (bool, pcommon.Timestamp) {
		p := pmetric.NewHistogramDataPoint()
		p.SetStartTimestamp(start)
		p.SetTimestamp(end)
		p.SetCount(1)
		p.SetSum(1)
		return n.NormalizeHistogramDataPoint(p, 1), p.StartTimestamp()
	},
	"exponential histogram": func(n Normalizer, start, end pcommon.Timestamp) (bool, pcommon.Timestamp) {
		p := pmetric.NewExponentialHistogramDataPoint()
		p.SetStartTimestamp(start)
		p.SetTimestamp(end)
		p.SetCount(1)
		p.SetSum(1)
		return n.NormalizeExponentialHistogramDataPoint(p, 1), p.StartTimestamp()
	},
	"summary": func(n Normalizer, start, end pcommon.Timestamp) (bool, pcommon.Timestamp) {
		p := pmetric.NewSummaryDataPoint()
		p.SetStartTimestamp(start)
		p.SetTimestamp(end)
		p.SetCount(1)
		p.SetSum(1)
		return n.NormalizeSummaryDataPoint(p, 1), p.StartTimestamp()
	},
}

// Start and end are 300ns apart in the same microsecond, which Cloud
// Monitoring sees as start == end.
var (
	sameMicroStart = pcommon.NewTimestampFromTime(time.Date(2026, 1, 1, 0, 0, 0, 123456100, time.UTC))
	sameMicroEnd   = pcommon.NewTimestampFromTime(time.Date(2026, 1, 1, 0, 0, 0, 123456400, time.UTC))
	// Also 300ns apart, but across a microsecond boundary.
	crossMicroStart = pcommon.NewTimestampFromTime(time.Date(2026, 1, 1, 0, 0, 0, 123456900, time.UTC))
	crossMicroEnd   = pcommon.NewTimestampFromTime(time.Date(2026, 1, 1, 0, 0, 0, 123457200, time.UTC))
)

func TestStandardNormalizerSubMicrosecondInterval(t *testing.T) {
	for name, normalize := range pointTypes {
		t.Run(name, func(t *testing.T) {
			shutdown := make(chan struct{})
			defer close(shutdown)

			// Same microsecond: treated like a reset point, cached and not exported.
			kept, _ := normalize(NewStandardNormalizer(shutdown, zap.NewNop()), sameMicroStart, sameMicroEnd)
			assert.False(t, kept)

			// Different microseconds: a valid interval, exported unchanged.
			kept, start := normalize(NewStandardNormalizer(shutdown, zap.NewNop()), crossMicroStart, crossMicroEnd)
			assert.True(t, kept)
			assert.Equal(t, crossMicroStart, start)
		})
	}
}

func TestDisabledNormalizerSubMicrosecondInterval(t *testing.T) {
	for name, normalize := range pointTypes {
		t.Run(name, func(t *testing.T) {
			// Same microsecond: the start is moved to end - 1ms.
			kept, start := normalize(NewDisabledNormalizer(), sameMicroStart, sameMicroEnd)
			assert.True(t, kept)
			assert.Equal(t, pcommon.Timestamp(uint64(sameMicroEnd)-uint64(time.Millisecond)), start)

			// Different microseconds: left unchanged.
			kept, start = normalize(NewDisabledNormalizer(), crossMicroStart, crossMicroEnd)
			assert.True(t, kept)
			assert.Equal(t, crossMicroStart, start)
		})
	}
}
