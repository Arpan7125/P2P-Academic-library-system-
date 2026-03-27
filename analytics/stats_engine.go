package analytics

import (
	"math"
	"sort"
)

// ============================================================================
// GO CONCEPT: MATHEMATICAL COMPUTATIONS (STATS Engine)
// ============================================================================

// Mean calculates the average of a slice of floats
func Mean(data []float64) float64 {
	if len(data) == 0 {
		return 0
	}
	sum := 0.0
	for _, v := range data {
		sum += v
	}
	return sum / float64(len(data))
}

// Variance calculates the population variance of a slice of floats
func Variance(data []float64) float64 {
	if len(data) == 0 {
		return 0
	}
	m := Mean(data)
	sum := 0.0
	for _, v := range data {
		diff := v - m
		sum += diff * diff
	}
	return sum / float64(len(data))
}

// StdDev calculates the standard deviation
func StdDev(data []float64) float64 {
	return math.Sqrt(Variance(data))
}

// ZScore calculates how many standard deviations a value is from the mean
// This is used for outlier detection (e.g., catching malicious raters)
func ZScore(value, mean, stdDev float64) float64 {
	if stdDev == 0 {
		return 0
	}
	return (value - mean) / stdDev
}

// Percentile calculates a given percentile using linear interpolation
// p should be between 0.0 and 100.0
func Percentile(data []float64, p float64) float64 {
	if len(data) == 0 {
		return 0
	}
	if len(data) == 1 {
		return data[0]
	}

	// Create a copy to not mutate the original array
	sorted := make([]float64, len(data))
	copy(sorted, data)
	sort.Float64s(sorted)

	// Linear interpolation
	index := (p / 100.0) * float64(len(sorted)-1)
	lower := int(math.Floor(index))
	upper := int(math.Ceil(index))
	weight := index - float64(lower)

	if lower == upper {
		return sorted[lower]
	}

	return sorted[lower]*(1-weight) + sorted[upper]*weight
}

// WeightedReputationScore applies an advanced formula combining linear metrics
// with statistical consistency (standard deviation of ratings).
// A user with highly consistent 4-star ratings gets a better score than
// a user fluctuating between 1 and 5 stars.
func WeightedReputationScore(uploads, downloads int, meanRating, ratingStdDev float64) int {
	baseScore := (float64(uploads) * 2.0) - float64(downloads)
	
	// Reward high ratings, but penalize high variance (inconsistency)
	// A stdDev of 0 is perfect consistency. A stdDev > 1.0 implies heavy fluctuation.
	consistencyPenalty := ratingStdDev * 2.5
	
	ratingContribution := (meanRating * 10) - consistencyPenalty
	
	// Ensure rating contribution doesn't go below 0
	if ratingContribution < 0 {
		ratingContribution = 0
	}

	finalScore := int(math.Round(baseScore + ratingContribution))
	if finalScore < -100 { // Floor
		return -100
	}
	return finalScore
}
