package analytics

import (
	"math"
	"testing"
)

// Helper to assert floats with tolerance
func assertFloatClose(t *testing.T, expected, actual float64, tolerance float64) {
	t.Helper()
	if math.Abs(expected-actual) > tolerance {
		t.Errorf("Expected %f, got %f (diff %f > %f)", expected, actual, math.Abs(expected-actual), tolerance)
	}
}

func TestMean(t *testing.T) {
	tests := []struct {
		data     []float64
		expected float64
	}{
		{[]float64{1, 2, 3, 4, 5}, 3.0},
		{[]float64{10.5, 20.5}, 15.5},
		{[]float64{0, -5, 5}, 0.0},
		{[]float64{}, 0.0},
	}

	for _, tt := range tests {
		result := Mean(tt.data)
		assertFloatClose(t, tt.expected, result, 0.0001)
	}
}

func TestVarianceAndStdDev(t *testing.T) {
	data := []float64{2, 4, 4, 4, 5, 5, 7, 9}
	
	v := Variance(data)
	s := StdDev(data)

	// Population variance of [2, 4, 4, 4, 5, 5, 7, 9] is 4.0
	assertFloatClose(t, 4.0, v, 0.0001)
	
	// StdDev is sqrt(4) = 2.0
	assertFloatClose(t, 2.0, s, 0.0001)
}

func TestZScore(t *testing.T) {
	// If mean=50, stdDev=10
	z1 := ZScore(70, 50, 10) // should be 2.0
	assertFloatClose(t, 2.0, z1, 0.0001)

	z2 := ZScore(30, 50, 10) // should be -2.0
	assertFloatClose(t, -2.0, z2, 0.0001)

	// Zero stdDev guard
	z3 := ZScore(50, 50, 0)
	assertFloatClose(t, 0.0, z3, 0.0001)
}

func TestPercentile(t *testing.T) {
	data := []float64{43, 54, 56, 61, 62, 66, 68, 69, 69, 70, 71, 72, 77, 78, 79, 85, 87, 88, 89, 93, 95, 96, 98, 99, 99}
	
	// P50 is the median
	p50 := Percentile(data, 50.0)
	assertFloatClose(t, 77.0, p50, 0.0001)

	// Empty array
	assertFloatClose(t, 0.0, Percentile([]float64{}, 90), 0.0001)
}

func TestWeightedReputationScore(t *testing.T) {
	// 50 uploads, 10 downloads => Base: (50*2) - 10 = 90
	// Mean Rating = 4.5 => Base Rating = 45
	// Consistently good (stdDev 0) => +45
	// Total => 135
	scoreGood := WeightedReputationScore(50, 10, 4.5, 0.0)
	if scoreGood != 135 {
		t.Errorf("Expected 135, got %d", scoreGood)
	}

	// Highly inconsistent ratings (stdDev = 2.0 => penalty = 5.0)
	// Rating Base = 4.5*10 = 45. 45 - 5 = 40.
	// Total => 90 + 40 = 130
	scoreErratic := WeightedReputationScore(50, 10, 4.5, 2.0)
	if scoreErratic != 130 {
		t.Errorf("Expected 130, got %d", scoreErratic)
	}
}
