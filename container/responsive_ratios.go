package container

// Ratio is a fraction of a container width. It must be greater than 0 and lower
// than or equal to 1 to be used with ResponsiveContainer.SetRatios.
type Ratio = float32

// Predefined ratios, to be used with ResponsiveContainer.SetRatios.
const (
	// RatioFull is the full size of the container.
	RatioFull Ratio = 1.0

	// RatioHalf is half of the container width.
	RatioHalf Ratio = 0.5

	// RatioOneThird is one third of the container width.
	RatioOneThird Ratio = 1.0 / 3.0

	// RatioTwoThirds is two thirds of the container width.
	RatioTwoThirds Ratio = 2.0 / 3.0

	// RatioOneQuarter is one quarter of the container width.
	RatioOneQuarter Ratio = 0.25

	// RatioThreeQuarters is three quarters of the container width.
	RatioThreeQuarters Ratio = 0.75

	// RatioOneFifth is one fifth of the container width.
	RatioOneFifth Ratio = 0.2
)
